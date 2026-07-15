CREATE TABLE IF NOT EXISTS question_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    question_id UUID NOT NULL REFERENCES questions(id) ON DELETE CASCADE,
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'finished')),
    started_at TIMESTAMP NOT NULL DEFAULT now(),
    ended_at TIMESTAMP NULL,
    created_at TIMESTAMP NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_question_sessions_room_id ON question_sessions (room_id);
CREATE INDEX IF NOT EXISTS idx_question_sessions_question_id ON question_sessions (question_id);
CREATE INDEX IF NOT EXISTS idx_question_sessions_status ON question_sessions (status);
CREATE UNIQUE INDEX IF NOT EXISTS idx_question_sessions_one_active_per_room
    ON question_sessions (room_id)
    WHERE status = 'active';
