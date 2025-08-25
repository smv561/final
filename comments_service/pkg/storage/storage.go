// Пакет для работы с БД сервиса комментариев.
package storage

import (
	"context"
	"errors"
	"log"

	"github.com/jackc/pgx/v4/pgxpool"
)

// База данных комментариев.
type DB struct {
	pool *pgxpool.Pool
}

// Комментарий.
type Comment struct {
	ID      int    `json:"id"`
	NewsID  int    `json:"news_id"`
	Content string `json:"content"`
	PubTime int64  `json:"pub_time"`
}

// Конструктор базы данных.
func New() (*DB, error) {
	//connstr := "postgres://postgres:superadmin@localhost:5432/module36a"
	connstr := "postgres://postgres:superadmin@localhost:5432/comments"
	if connstr == "" {
		return nil, errors.New("не указано подключение к БД")
	}

	pool, err := pgxpool.Connect(context.Background(), connstr)
	if err != nil {
		return nil, err
	}

	// Проверяем соединение
	err = pool.Ping(context.Background())
	if err != nil {
		return nil, err
	}

	log.Println("Успешное подключение к базе данных комментариев")

	db := DB{
		pool: pool,
	}
	return &db, nil
}

// CreateComment создает новый комментарий.
func (db *DB) CreateComment(newsID int, content string, pubTime int64) error {
	_, err := db.pool.Exec(context.Background(), `
		INSERT INTO comments(news_id, content, pub_time)
		VALUES ($1, $2, $3)`,
		newsID,
		content,
		pubTime,
	)
	if err != nil {
		return err
	}

	return nil
}

// CommentsByNewsID возвращает все комментарии для указанной новости.
func (db *DB) CommentsByNewsID(newsID int) ([]Comment, error) {
	rows, err := db.pool.Query(context.Background(), `
		SELECT id, news_id, content, pub_time FROM comments
		WHERE news_id = $1
		ORDER BY pub_time DESC`,
		newsID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []Comment
	for rows.Next() {
		var c Comment
		err = rows.Scan(
			&c.ID,
			&c.NewsID,
			&c.Content,
			&c.PubTime,
		)
		if err != nil {
			return nil, err
		}
		comments = append(comments, c)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return comments, nil
}

// CommentCountByNewsID возвращает количество комментариев для новости.
func (db *DB) CommentCountByNewsID(newsID int) (int, error) {
	var count int
	err := db.pool.QueryRow(context.Background(), `
		SELECT COUNT(*) FROM comments
		WHERE news_id = $1`,
		newsID,
	).Scan(&count)

	if err != nil {
		return 0, err
	}

	return count, nil
}

// DeleteComment удаляет комментарий по ID.
func (db *DB) DeleteComment(commentID int) error {
	_, err := db.pool.Exec(context.Background(), `
		DELETE FROM comments
		WHERE id = $1`,
		commentID,
	)

	return err
}

// Close закрывает соединение с базой данных.
func (db *DB) Close() {
	db.pool.Close()
}
