-- schema.sql для news_service
-- Создание базы данных (если еще не создана)
DROP TABLE IF EXISTS news;

-- Создание таблицы новостей
CREATE TABLE IF NOT EXISTS news (
    id SERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    content TEXT NOT NULL,
    pub_time BIGINT NOT NULL,
    link TEXT NOT NULL UNIQUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Создание индексов для улучшения производительности
CREATE INDEX IF NOT EXISTS idx_news_pub_time ON news(pub_time DESC);
CREATE INDEX IF NOT EXISTS idx_news_title ON news USING gin(to_tsvector('russian', title));
CREATE INDEX IF NOT EXISTS idx_news_content ON news USING gin(to_tsvector('russian', content));

-- Индекс для полнотекстового поиска (если планируется использовать)
CREATE INDEX IF NOT EXISTS idx_news_search ON news USING gin(
    to_tsvector('russian', title || ' ' || content)
);

-- Комментарии к таблице и колонкам
COMMENT ON TABLE news IS 'Таблица для хранения новостей из RSS-лент';
COMMENT ON COLUMN news.id IS 'Уникальный идентификатор новости';
COMMENT ON COLUMN news.title IS 'Заголовок новости';
COMMENT ON COLUMN news.content IS 'Содержание новости (очищенное от HTML тегов)';
COMMENT ON COLUMN news.pub_time IS 'Время публикации в Unix timestamp';
COMMENT ON COLUMN news.link IS 'Ссылка на оригинальную новость (уникальная)';
COMMENT ON COLUMN news.created_at IS 'Время добавления записи в базу данных';
