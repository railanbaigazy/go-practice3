CREATE TABLE categories (
    id SERIAL PRIMARY KEY,
    user_id INT,
    name TEXT NOT NULL,
    CONSTRAINT fk_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT unique_user_category UNIQUE (user_id, name)
);

CREATE INDEX idx_categories_user_id ON categories(user_id);