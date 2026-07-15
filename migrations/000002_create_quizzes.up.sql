CREATE TABLE IF NOT EXISTS quizzes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organizer_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    description TEXT NULL,
    status TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published', 'archived')),
    default_time_limit_seconds INT NOT NULL DEFAULT 30 CHECK (default_time_limit_seconds BETWEEN 5 AND 300),
    created_at TIMESTAMP NOT NULL DEFAULT now(),
    updated_at TIMESTAMP NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_quizzes_organizer_id ON quizzes (organizer_id);

DROP TRIGGER IF EXISTS quizzes_set_updated_at ON quizzes;

CREATE TRIGGER quizzes_set_updated_at
BEFORE UPDATE ON quizzes
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

