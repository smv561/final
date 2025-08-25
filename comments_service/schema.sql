-- Удаляем таблицу если существует
DROP TABLE IF EXISTS comments;

-- Создаем таблицу комментариев
CREATE TABLE comments (
    id SERIAL PRIMARY KEY,
    news_id INTEGER NOT NULL,
    content TEXT NOT NULL,
    pub_time INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    -- Внешний ключ на таблицу новостей
    CONSTRAINT fk_news
        FOREIGN KEY (news_id) 
        REFERENCES news(id)
        ON DELETE CASCADE
);

-- Создаем индекс для быстрого поиска комментариев по news_id
CREATE INDEX idx_comments_news_id ON comments(news_id);

-- Создаем индекс для сортировки по времени
CREATE INDEX idx_comments_pub_time ON comments(pub_time DESC);