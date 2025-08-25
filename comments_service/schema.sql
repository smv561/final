CREATE TABLE comments (
    id SERIAL PRIMARY KEY,
    news_id INTEGER NOT NULL,
    content TEXT NOT NULL,
    pub_time INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_comments_news_id ON comments(news_id);
CREATE INDEX idx_comments_pub_time ON comments(pub_time DESC);