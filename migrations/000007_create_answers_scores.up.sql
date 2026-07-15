CREATE TABLE IF NOT EXISTS participant_answers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    question_session_id UUID NOT NULL REFERENCES question_sessions(id) ON DELETE CASCADE,
    question_id UUID NOT NULL REFERENCES questions(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    is_correct BOOLEAN NOT NULL DEFAULT false,
    points_awarded INT NOT NULL DEFAULT 0 CHECK (points_awarded >= 0),
    answered_at TIMESTAMP NOT NULL DEFAULT now(),
    UNIQUE (question_session_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_participant_answers_room_id ON participant_answers (room_id);
CREATE INDEX IF NOT EXISTS idx_participant_answers_question_session_id ON participant_answers (question_session_id);
CREATE INDEX IF NOT EXISTS idx_participant_answers_question_id ON participant_answers (question_id);
CREATE INDEX IF NOT EXISTS idx_participant_answers_user_id ON participant_answers (user_id);

CREATE TABLE IF NOT EXISTS participant_answer_options (
    participant_answer_id UUID NOT NULL REFERENCES participant_answers(id) ON DELETE CASCADE,
    answer_option_id UUID NOT NULL REFERENCES answer_options(id) ON DELETE CASCADE,
    PRIMARY KEY (participant_answer_id, answer_option_id)
);

CREATE INDEX IF NOT EXISTS idx_participant_answer_options_answer_option_id
    ON participant_answer_options (answer_option_id);

CREATE TABLE IF NOT EXISTS scores (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    points INT NOT NULL DEFAULT 0 CHECK (points >= 0),
    updated_at TIMESTAMP NOT NULL DEFAULT now(),
    UNIQUE (room_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_scores_room_id ON scores (room_id);
CREATE INDEX IF NOT EXISTS idx_scores_user_id ON scores (user_id);

DROP TRIGGER IF EXISTS scores_set_updated_at ON scores;
CREATE TRIGGER scores_set_updated_at
BEFORE UPDATE ON scores
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();
