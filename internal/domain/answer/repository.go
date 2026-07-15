package answer

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"quiz-backend/internal/domain/question"
	"quiz-backend/internal/domain/room"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) Submit(ctx context.Context, roomID, userID, questionSessionID uuid.UUID, selectedOptionIDs []uuid.UUID) (*ParticipantAnswer, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin submit answer transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var roomStatus room.Status
	var currentQuestionID uuid.NullUUID
	err = tx.QueryRow(ctx, `
		SELECT status, current_question_id
		FROM rooms
		WHERE id = $1
		FOR SHARE
	`, roomID).Scan(&roomStatus, &currentQuestionID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRoomNotFound
		}
		return nil, fmt.Errorf("lock answer room: %w", err)
	}

	var joined bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM room_players WHERE room_id = $1 AND user_id = $2
		)
	`, roomID, userID).Scan(&joined); err != nil {
		return nil, fmt.Errorf("check answer room player: %w", err)
	}
	if !joined {
		return nil, ErrForbidden
	}
	if roomStatus != room.StatusActive {
		return nil, ErrRoomNotActive
	}

	var questionID uuid.UUID
	var sessionStatus room.QuestionSessionStatus
	var questionType question.Type
	var questionPoints int
	var expired bool
	err = tx.QueryRow(ctx, `
		SELECT qs.question_id,
			qs.status,
			q.type,
			q.points,
			clock_timestamp() >= qs.started_at + make_interval(
				secs => COALESCE(q.time_limit_seconds, quiz.default_time_limit_seconds)
			) AS expired
		FROM question_sessions qs
		JOIN questions q ON q.id = qs.question_id
		JOIN quizzes quiz ON quiz.id = q.quiz_id
		WHERE qs.id = $1 AND qs.room_id = $2
		FOR SHARE OF qs, q, quiz
	`, questionSessionID, roomID).Scan(
		&questionID,
		&sessionStatus,
		&questionType,
		&questionPoints,
		&expired,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrQuestionSessionNotFound
		}
		return nil, fmt.Errorf("get active answer question session: %w", err)
	}
	if sessionStatus != room.QuestionSessionActive {
		return nil, ErrQuestionSessionNotActive
	}
	if !currentQuestionID.Valid || currentQuestionID.UUID != questionID {
		return nil, ErrQuestionMismatch
	}
	if expired {
		return nil, ErrQuestionExpired
	}
	if len(selectedOptionIDs) == 0 {
		return nil, ErrNoSelectedOptions
	}
	if hasDuplicateUUIDs(selectedOptionIDs) {
		return nil, ErrDuplicateOptions
	}
	if questionType == question.TypeSingle && len(selectedOptionIDs) != 1 {
		return nil, ErrInvalidSingleSelection
	}

	selected := make(map[uuid.UUID]struct{}, len(selectedOptionIDs))
	for _, id := range selectedOptionIDs {
		selected[id] = struct{}{}
	}
	correct := make(map[uuid.UUID]struct{})
	validSelectedCount := 0
	rows, err := tx.Query(ctx, `
		SELECT id, is_correct
		FROM answer_options
		WHERE question_id = $1
		FOR SHARE
	`, questionID)
	if err != nil {
		return nil, fmt.Errorf("load current answer options: %w", err)
	}
	for rows.Next() {
		var optionID uuid.UUID
		var isCorrect bool
		if err := rows.Scan(&optionID, &isCorrect); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan current answer option: %w", err)
		}
		if isCorrect {
			correct[optionID] = struct{}{}
		}
		if _, exists := selected[optionID]; exists {
			validSelectedCount++
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("iterate current answer options: %w", err)
	}
	rows.Close()
	if validSelectedCount != len(selected) {
		return nil, ErrInvalidSelectedOptions
	}

	isCorrect := isCorrectSelection(selected, correct)
	pointsAwarded := 0
	if isCorrect {
		pointsAwarded = questionPoints
	}

	item := &ParticipantAnswer{
		RoomID:            roomID,
		QuestionSessionID: questionSessionID,
		QuestionID:        questionID,
		UserID:            userID,
		SelectedOptionIDs: append([]uuid.UUID(nil), selectedOptionIDs...),
		IsCorrect:         isCorrect,
		PointsAwarded:     pointsAwarded,
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO participant_answers (
			room_id, question_session_id, question_id, user_id, is_correct, points_awarded, answered_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, clock_timestamp())
		RETURNING id, answered_at
	`, roomID, questionSessionID, questionID, userID, isCorrect, pointsAwarded).Scan(
		&item.ID,
		&item.AnsweredAt,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrAlreadyAnswered
		}
		return nil, fmt.Errorf("create participant answer: %w", err)
	}

	for _, optionID := range selectedOptionIDs {
		if _, err := tx.Exec(ctx, `
			INSERT INTO participant_answer_options (participant_answer_id, answer_option_id)
			VALUES ($1, $2)
		`, item.ID, optionID); err != nil {
			return nil, fmt.Errorf("create participant answer option: %w", err)
		}
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO scores (room_id, user_id, points)
		VALUES ($1, $2, $3)
		ON CONFLICT (room_id, user_id) DO UPDATE
		SET points = scores.points + EXCLUDED.points
	`, roomID, userID, pointsAwarded); err != nil {
		return nil, fmt.Errorf("update participant score: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit submit answer transaction: %w", err)
	}
	return item, nil
}

func (r *PostgresRepository) GetRoomAccess(ctx context.Context, roomID, userID uuid.UUID) (*RoomAccess, error) {
	const queryText = `
		SELECT r.organizer_id,
			EXISTS (
				SELECT 1 FROM room_players rp
				WHERE rp.room_id = r.id AND rp.user_id = $2
			)
		FROM rooms r
		WHERE r.id = $1
	`
	var access RoomAccess
	if err := r.pool.QueryRow(ctx, queryText, roomID, userID).Scan(&access.OrganizerID, &access.Joined); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRoomNotFound
		}
		return nil, fmt.Errorf("get answer room access: %w", err)
	}
	return &access, nil
}

func (r *PostgresRepository) ListLeaderboard(ctx context.Context, roomID uuid.UUID) ([]LeaderboardEntry, error) {
	const queryText = `
		SELECT rp.user_id, rp.display_name, COALESCE(s.points, 0) AS points
		FROM room_players rp
		LEFT JOIN scores s ON s.room_id = rp.room_id AND s.user_id = rp.user_id
		WHERE rp.room_id = $1
		ORDER BY COALESCE(s.points, 0) DESC, rp.joined_at ASC
	`
	rows, err := r.pool.Query(ctx, queryText, roomID)
	if err != nil {
		return nil, fmt.Errorf("list room leaderboard: %w", err)
	}
	defer rows.Close()

	items := make([]LeaderboardEntry, 0)
	for rows.Next() {
		var item LeaderboardEntry
		if err := rows.Scan(&item.UserID, &item.DisplayName, &item.Points); err != nil {
			return nil, fmt.Errorf("scan room leaderboard entry: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate room leaderboard: %w", err)
	}
	return items, nil
}

func (r *PostgresRepository) GetMyAnswer(ctx context.Context, roomID, userID, questionSessionID uuid.UUID) (*ParticipantAnswer, error) {
	const answerQuery = `
		SELECT id, room_id, question_session_id, question_id, user_id,
			is_correct, points_awarded, answered_at
		FROM participant_answers
		WHERE room_id = $1 AND user_id = $2 AND question_session_id = $3
	`
	var item ParticipantAnswer
	err := r.pool.QueryRow(ctx, answerQuery, roomID, userID, questionSessionID).Scan(
		&item.ID,
		&item.RoomID,
		&item.QuestionSessionID,
		&item.QuestionID,
		&item.UserID,
		&item.IsCorrect,
		&item.PointsAwarded,
		&item.AnsweredAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrAnswerNotFound
		}
		return nil, fmt.Errorf("get participant answer: %w", err)
	}

	rows, err := r.pool.Query(ctx, `
		SELECT pao.answer_option_id
		FROM participant_answer_options pao
		JOIN answer_options ao ON ao.id = pao.answer_option_id
		WHERE pao.participant_answer_id = $1
		ORDER BY ao.position
	`, item.ID)
	if err != nil {
		return nil, fmt.Errorf("list participant selected options: %w", err)
	}
	defer rows.Close()
	item.SelectedOptionIDs = make([]uuid.UUID, 0)
	for rows.Next() {
		var optionID uuid.UUID
		if err := rows.Scan(&optionID); err != nil {
			return nil, fmt.Errorf("scan participant selected option: %w", err)
		}
		item.SelectedOptionIDs = append(item.SelectedOptionIDs, optionID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate participant selected options: %w", err)
	}
	return &item, nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
