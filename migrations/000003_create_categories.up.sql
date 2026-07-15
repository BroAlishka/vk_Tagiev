CREATE TABLE IF NOT EXISTS categories (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL UNIQUE,
    created_at TIMESTAMP NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_categories_name ON categories (name);

CREATE TABLE IF NOT EXISTS quiz_categories (
    quiz_id UUID NOT NULL REFERENCES quizzes(id) ON DELETE CASCADE,
    category_id UUID NOT NULL REFERENCES categories(id) ON DELETE CASCADE,
    PRIMARY KEY (quiz_id, category_id)
);

CREATE INDEX IF NOT EXISTS idx_quiz_categories_quiz_id ON quiz_categories (quiz_id);
CREATE INDEX IF NOT EXISTS idx_quiz_categories_category_id ON quiz_categories (category_id);

INSERT INTO categories (name)
VALUES
    ('Спорт'),
    ('История'),
    ('География'),
    ('Кино'),
    ('Музыка'),
    ('Наука'),
    ('Игры'),
    ('Разное')
ON CONFLICT (name) DO NOTHING;
