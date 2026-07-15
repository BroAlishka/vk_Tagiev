CREATE TABLE IF NOT EXISTS questions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    quiz_id UUID NOT NULL REFERENCES quizzes(id) ON DELETE CASCADE,
    category_id UUID NULL REFERENCES categories(id) ON DELETE SET NULL,
    text TEXT NOT NULL,
    image_url TEXT NULL,
    type TEXT NOT NULL CHECK (type IN ('single', 'multiple')),
    time_limit_seconds INT NULL CHECK (time_limit_seconds IS NULL OR time_limit_seconds BETWEEN 5 AND 300),
    position INT NOT NULL CHECK (position >= 1),
    points INT NOT NULL DEFAULT 1 CHECK (points >= 1),
    created_at TIMESTAMP NOT NULL DEFAULT now(),
    updated_at TIMESTAMP NOT NULL DEFAULT now(),
    UNIQUE (quiz_id, position)
);

CREATE INDEX IF NOT EXISTS idx_questions_quiz_id ON questions (quiz_id);
CREATE INDEX IF NOT EXISTS idx_questions_category_id ON questions (category_id);

CREATE TABLE IF NOT EXISTS answer_options (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    question_id UUID NOT NULL REFERENCES questions(id) ON DELETE CASCADE,
    text TEXT NOT NULL,
    is_correct BOOLEAN NOT NULL DEFAULT false,
    position INT NOT NULL CHECK (position >= 1),
    created_at TIMESTAMP NOT NULL DEFAULT now(),
    updated_at TIMESTAMP NOT NULL DEFAULT now(),
    UNIQUE (question_id, position)
);

CREATE INDEX IF NOT EXISTS idx_answer_options_question_id ON answer_options (question_id);

DROP TRIGGER IF EXISTS questions_set_updated_at ON questions;
CREATE TRIGGER questions_set_updated_at
BEFORE UPDATE ON questions
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

DROP TRIGGER IF EXISTS answer_options_set_updated_at ON answer_options;
CREATE TRIGGER answer_options_set_updated_at
BEFORE UPDATE ON answer_options
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

