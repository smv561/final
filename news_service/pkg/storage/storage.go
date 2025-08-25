// Пакет для работы с БД приложения GoNews.
package storage

import (
	"context"
	"errors"

	pgx4 "github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/pgxpool"
)

// База данных.
type DB struct {
	pool *pgxpool.Pool
}

// Публикация, получаемая из RSS.
type Post struct {
	ID      int    // номер записи
	Title   string // заголовок публикации
	Content string // содержание публикации
	PubTime int64  // время публикации
	Link    string // ссылка на источник
}

func New() (*DB, error) {
	//connstr := os.Getenv("newsdb")
	//connstr := "postgres://postgres:superadmin@localhost:5432/module36a"
	connstr := "postgres://postgres:superadmin@localhost:5432/news"
	if connstr == "" {
		return nil, errors.New("не указано подключение к БД")
	}
	pool, err := pgxpool.Connect(context.Background(), connstr)
	if err != nil {
		return nil, err
	}
	db := DB{
		pool: pool,
	}
	return &db, nil
}

func (db *DB) StoreNews(news []Post) error {
	for _, post := range news {
		_, err := db.pool.Exec(context.Background(), `
		INSERT INTO news(title, content, pub_time, link)
		VALUES ($1, $2, $3, $4)`,
			post.Title,
			post.Content,
			post.PubTime,
			post.Link,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

// News возвращает последние новости из БД.
func (db *DB) News(n int) ([]Post, error) {
	if n == 0 {
		n = 10
	}
	rows, err := db.pool.Query(context.Background(), `
	SELECT id, title, content, pub_time, link FROM news
	ORDER BY pub_time DESC
	LIMIT $1
	`,
		n,
	)
	if err != nil {
		return nil, err
	}
	var news []Post
	for rows.Next() {
		var p Post
		err = rows.Scan(
			&p.ID,
			&p.Title,
			&p.Content,
			&p.PubTime,
			&p.Link,
		)
		if err != nil {
			return nil, err
		}
		news = append(news, p)
	}
	return news, rows.Err()
}

// NewsCount возвращает общее количество новостей с учетом фильтра
func (db *DB) NewsCount(search string) (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM news`
	if search != "" {
		query += ` WHERE title ILIKE $1`
		err := db.pool.QueryRow(context.Background(), query, "%"+search+"%").Scan(&count)
		return count, err
	}
	err := db.pool.QueryRow(context.Background(), query).Scan(&count)
	return count, err
}

// NewsWithFilter возвращает новости с фильтрацией и пагинацией
func (db *DB) NewsWithFilter(search string, offset, limit int) ([]Post, error) {
	var rows pgx4.Rows
	var err error

	if search != "" {
		rows, err = db.pool.Query(context.Background(), `
			SELECT id, title, content, pub_time, link FROM news
			WHERE title ILIKE $1
			ORDER BY pub_time DESC
			LIMIT $2 OFFSET $3
			`,
			"%"+search+"%", limit, offset)
	} else {
		rows, err = db.pool.Query(context.Background(), `
			SELECT id, title, content, pub_time, link FROM news
			ORDER BY pub_time DESC
			LIMIT $1 OFFSET $2`,
			limit, offset)
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var news []Post
	for rows.Next() {
		var p Post
		err = rows.Scan(
			&p.ID,
			&p.Title,
			&p.Content,
			&p.PubTime,
			&p.Link,
		)
		if err != nil {
			return nil, err
		}
		news = append(news, p)
	}

	return news, rows.Err()
}

// NewsByID возвращает новость по ID
func (db *DB) NewsByID(id int) (Post, error) {
	var p Post
	err := db.pool.QueryRow(context.Background(), `
		SELECT id, title, content, pub_time, link FROM news
		WHERE id = $1`,
		id,
	).Scan(
		&p.ID,
		&p.Title,
		&p.Content,
		&p.PubTime,
		&p.Link,
	)

	return p, err
}
