package room

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"quiz-backend/internal/domain/question"
)

func (r *PostgresRepository) Start(ctx context.Context, id, organizerID uuid.UUID) (*Room, *QuestionSession, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("begin start room transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	item, err := getRoomForUpdate(ctx, tx, id)
	if err != nil {
		return nil, nil, err
	}
	if item.OrganizerID != organizerID {
		return nil, nil, ErrForbidden
	}
	if item.Status != StatusWaiting {
		return nil, nil, ErrRoomCannotBeStarted
	}

	var playersCount int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM room_players WHERE room_id = $1`, id).Scan(&playersCount); err != nil {
		return nil, nil, fmt.Errorf("count room players: %w", err)
	}
	if playersCount == 0 {
		return nil, nil, ErrRoomHasNoParticipants
	}

	var firstQuestionID uuid.UUID
	err = tx.QueryRow(ctx, `SELECT id FROM questions WHERE quiz_id = $1 ORDER BY position LIMIT 1`, item.QuizID).Scan(&firstQuestionID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil, ErrQuizHasNoQuestions
		}
		return nil, nil, fmt.Errorf("get first room question: %w", err)
	}

	item, err = updateRoomLiveState(ctx, tx, id, StatusActive, &firstQuestionID, true)
	if err != nil {
		return nil, nil, err
	}
	session, err := createQuestionSession(ctx, tx, id, firstQuestionID)
	if err != nil {
		return nil, nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, nil, fmt.Errorf("commit start room transaction: %w", err)
	}
	return item, session, nil
}

func (r *PostgresRepository) NextQuestion(ctx context.Context, id, organizerID uuid.UUID) (*Room, *QuestionSession, *uuid.UUID, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("begin next question transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	item, err := getRoomForUpdate(ctx, tx, id)
	if err != nil {
		return nil, nil, nil, err
	}
	if item.OrganizerID != organizerID {
		return nil, nil, nil, ErrForbidden
	}
	if item.Status != StatusActive {
		return nil, nil, nil, ErrRoomNotActive
	}
	if item.CurrentQuestionID == nil {
		return nil, nil, nil, ErrNoActiveQuestion
	}

	var finishedSessionID uuid.UUID
	err = tx.QueryRow(ctx, `
		UPDATE question_sessions
		SET status = 'finished', ended_at = now()
		WHERE room_id = $1 AND status = 'active'
		RETURNING id
	`, id).Scan(&finishedSessionID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil, nil, ErrNoActiveQuestion
		}
		return nil, nil, nil, fmt.Errorf("finish active question session: %w", err)
	}

	var nextQuestionID uuid.UUID
	err = tx.QueryRow(ctx, `
		SELECT next_question.id
		FROM questions current_question
		JOIN questions next_question
		  ON next_question.quiz_id = current_question.quiz_id
		 AND next_question.position > current_question.position
		WHERE current_question.id = $1
		ORDER BY next_question.position
		LIMIT 1
	`, *item.CurrentQuestionID).Scan(&nextQuestionID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, nil, fmt.Errorf("get next room question: %w", err)
	}

	if errors.Is(err, pgx.ErrNoRows) {
		item, err = updateRoomLiveState(ctx, tx, id, StatusFinished, nil, false)
		if err != nil {
			return nil, nil, nil, err
		}
		if err := tx.Commit(ctx); err != nil {
			return nil, nil, nil, fmt.Errorf("commit finish exhausted room transaction: %w", err)
		}
		return item, nil, &finishedSessionID, nil
	}

	item, err = updateRoomLiveState(ctx, tx, id, StatusActive, &nextQuestionID, false)
	if err != nil {
		return nil, nil, nil, err
	}
	session, err := createQuestionSession(ctx, tx, id, nextQuestionID)
	if err != nil {
		return nil, nil, nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, nil, nil, fmt.Errorf("commit next question transaction: %w", err)
	}
	return item, session, &finishedSessionID, nil
}

func (r *PostgresRepository) Finish(ctx context.Context, id, organizerID uuid.UUID) (*Room, *uuid.UUID, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("begin finish room transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	item, err := getRoomForUpdate(ctx, tx, id)
	if err != nil {
		return nil, nil, err
	}
	if item.OrganizerID != organizerID {
		return nil, nil, ErrForbidden
	}
	if item.Status != StatusActive {
		return nil, nil, ErrRoomNotActive
	}

	var finishedSessionID *uuid.UUID
	var sessionID uuid.UUID
	err = tx.QueryRow(ctx, `
		UPDATE question_sessions
		SET status = 'finished', ended_at = now()
		WHERE room_id = $1 AND status = 'active'
		RETURNING id
	`, id).Scan(&sessionID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, fmt.Errorf("finish active question session: %w", err)
	}
	if err == nil {
		finishedSessionID = &sessionID
	}

	item, err = updateRoomLiveState(ctx, tx, id, StatusFinished, nil, false)
	if err != nil {
		return nil, nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, nil, fmt.Errorf("commit finish room transaction: %w", err)
	}
	return item, finishedSessionID, nil
}

func (r *PostgresRepository) GetCurrentQuestion(ctx context.Context, id uuid.UUID) (*CurrentQuestion, error) {
	const queryText = `
		SELECT qs.id, qs.room_id, qs.started_at,
			q.id, q.quiz_id, q.category_id, q.text, q.image_url, q.type,
			q.time_limit_seconds, q.position, q.points,
			qs.started_at + make_interval(secs => COALESCE(q.time_limit_seconds, quiz.default_time_limit_seconds))
		FROM rooms r
		JOIN question_sessions qs ON qs.room_id = r.id AND qs.status = 'active'
		JOIN questions q ON q.id = r.current_question_id AND q.id = qs.question_id
		JOIN quizzes quiz ON quiz.id = r.quiz_id
		WHERE r.id = $1 AND r.status = 'active'
	`

	var result CurrentQuestion
	var item question.Question
	var categoryID uuid.NullUUID
	var imageURL sql.NullString
	var timeLimit sql.NullInt32
	err := r.pool.QueryRow(ctx, queryText, id).Scan(
		&result.SessionID, &result.RoomID, &result.StartedAt,
		&item.ID, &item.QuizID, &categoryID, &item.Text, &imageURL, &item.Type,
		&timeLimit, &item.Position, &item.Points,
		&result.EndsAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNoActiveQuestion
		}
		return nil, fmt.Errorf("get current question: %w", err)
	}
	if categoryID.Valid {
		item.CategoryID = &categoryID.UUID
	}
	if imageURL.Valid {
		item.ImageURL = &imageURL.String
	}
	if timeLimit.Valid {
		value := int(timeLimit.Int32)
		item.TimeLimitSeconds = &value
	}

	rows, err := r.pool.Query(ctx, `
		SELECT id, question_id, text, position
		FROM answer_options
		WHERE question_id = $1
		ORDER BY position
	`, item.ID)
	if err != nil {
		return nil, fmt.Errorf("list live answer options: %w", err)
	}
	defer rows.Close()
	item.Options = make([]question.AnswerOption, 0)
	for rows.Next() {
		var option question.AnswerOption
		if err := rows.Scan(&option.ID, &option.QuestionID, &option.Text, &option.Position); err != nil {
			return nil, fmt.Errorf("scan live answer option: %w", err)
		}
		item.Options = append(item.Options, option)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate live answer options: %w", err)
	}
	result.Question = item
	return &result, nil
}

func getRoomForUpdate(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*Room, error) {
	const queryText = `
		SELECT id, quiz_id, organizer_id, code, status, current_question_id,
			0 AS players_count, started_at, finished_at, created_at, updated_at
		FROM rooms
		WHERE id = $1
		FOR UPDATE
	`
	item, err := scanRoom(tx.QueryRow(ctx, queryText, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return item, nil
}

func updateRoomLiveState(ctx context.Context, tx pgx.Tx, id uuid.UUID, status Status, questionID *uuid.UUID, starting bool) (*Room, error) {
	const queryText = `
		UPDATE rooms
		SET status = $2,
			current_question_id = $3,
			started_at = CASE WHEN $4 THEN now() ELSE started_at END,
			finished_at = CASE WHEN $2 = 'finished' THEN now() ELSE finished_at END
		WHERE id = $1
		RETURNING id, quiz_id, organizer_id, code, status, current_question_id,
			0 AS players_count, started_at, finished_at, created_at, updated_at
	`
	item, err := scanRoom(tx.QueryRow(ctx, queryText, id, status, questionID, starting))
	if err != nil {
		return nil, fmt.Errorf("update room live state: %w", err)
	}
	return item, nil
}

func createQuestionSession(ctx context.Context, tx pgx.Tx, roomID, questionID uuid.UUID) (*QuestionSession, error) {
	const queryText = `
		INSERT INTO question_sessions (room_id, question_id)
		VALUES ($1, $2)
		RETURNING id, room_id, question_id, status, started_at
	`
	var item QuestionSession
	err := tx.QueryRow(ctx, queryText, roomID, questionID).Scan(
		&item.ID, &item.RoomID, &item.QuestionID, &item.Status,
		&item.StartedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create question session: %w", err)
	}
	return &item, nil
}
