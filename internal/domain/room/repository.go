package room

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"quiz-backend/internal/db"
)

var (
	ErrNotFound          = errors.New("room not found")
	ErrQuizNotFound      = errors.New("quiz not found")
	ErrCodeAlreadyExists = errors.New("room code already exists")
)

type Repository interface {
	GetQuizInfo(ctx context.Context, quizID uuid.UUID) (*QuizInfo, error)
	Create(ctx context.Context, item *Room) error
	GetByID(ctx context.Context, id uuid.UUID) (*Room, error)
	ListHistory(ctx context.Context, userID uuid.UUID, role string) ([]*HistoryItem, error)
	JoinByCode(ctx context.Context, code string, userID uuid.UUID, displayName string) (*Room, *Player, bool, error)
	IsPlayerInRoom(ctx context.Context, roomID, userID uuid.UUID) (bool, error)
	ListPlayers(ctx context.Context, roomID uuid.UUID) ([]*Player, error)
	Cancel(ctx context.Context, id uuid.UUID) error
	Start(ctx context.Context, id, organizerID uuid.UUID) (*Room, *QuestionSession, error)
	NextQuestion(ctx context.Context, id, organizerID uuid.UUID) (*Room, *QuestionSession, *uuid.UUID, error)
	Finish(ctx context.Context, id, organizerID uuid.UUID) (*Room, *uuid.UUID, error)
	GetCurrentQuestion(ctx context.Context, id uuid.UUID) (*CurrentQuestion, error)
}

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) GetQuizInfo(ctx context.Context, quizID uuid.UUID) (*QuizInfo, error) {
	const query = `
		SELECT q.organizer_id, q.status, COUNT(questions.id)
		FROM quizzes q
		LEFT JOIN questions ON questions.quiz_id = q.id
		WHERE q.id = $1
		GROUP BY q.id, q.organizer_id, q.status
	`

	var info QuizInfo
	var questionsCount int64
	err := r.pool.QueryRow(ctx, query, quizID).Scan(&info.OrganizerID, &info.Status, &questionsCount)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrQuizNotFound
		}

		return nil, fmt.Errorf("get quiz info: %w", err)
	}
	info.QuestionsCount = int(questionsCount)

	return &info, nil
}

func (r *PostgresRepository) Create(ctx context.Context, item *Room) error {
	const query = `
		INSERT INTO rooms (quiz_id, organizer_id, code)
		VALUES ($1, $2, $3)
		RETURNING id, status, created_at, updated_at
	`

	err := r.pool.QueryRow(ctx, query, item.QuizID, item.OrganizerID, item.Code).Scan(
		&item.ID,
		&item.Status,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		return mapPostgresError(err, "create room")
	}
	return nil
}

func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*Room, error) {
	const query = `
		SELECT r.id,
			r.quiz_id,
			r.organizer_id,
			r.code,
			r.status,
			r.current_question_id,
			COUNT(rp.id) AS players_count,
			r.started_at,
			r.finished_at,
			r.created_at,
			r.updated_at
		FROM rooms r
		LEFT JOIN room_players rp ON rp.room_id = r.id
		WHERE r.id = $1
		GROUP BY r.id
	`

	item, err := scanRoom(r.pool.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}

		return nil, err
	}

	return item, nil
}

func (r *PostgresRepository) ListHistory(ctx context.Context, userID uuid.UUID, role string) ([]*HistoryItem, error) {
	const query = `
		SELECT r.id,
			r.quiz_id,
			q.title,
			r.code,
			r.status,
			(SELECT COUNT(*) FROM room_players rp_count WHERE rp_count.room_id = r.id),
			CASE WHEN $2 = 'participant' THEN COALESCE(s.points, 0) END,
			r.started_at,
			r.finished_at,
			r.created_at
		FROM rooms r
		JOIN quizzes q ON q.id = r.quiz_id
		LEFT JOIN scores s ON s.room_id = r.id AND s.user_id = $1
		WHERE ($2 = 'organizer' AND r.organizer_id = $1)
			OR ($2 = 'participant' AND EXISTS (
				SELECT 1 FROM room_players rp
				WHERE rp.room_id = r.id AND rp.user_id = $1
			))
		ORDER BY COALESCE(r.finished_at, r.started_at, r.created_at) DESC
	`

	rows, err := r.pool.Query(ctx, query, userID, role)
	if err != nil {
		return nil, fmt.Errorf("list room history: %w", err)
	}
	defer rows.Close()

	items := make([]*HistoryItem, 0)
	for rows.Next() {
		var item HistoryItem
		var playersCount int64
		var myPoints sql.NullInt64
		var startedAt, finishedAt sql.NullTime
		if err := rows.Scan(
			&item.ID,
			&item.QuizID,
			&item.QuizTitle,
			&item.Code,
			&item.Status,
			&playersCount,
			&myPoints,
			&startedAt,
			&finishedAt,
			&item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan room history: %w", err)
		}
		item.PlayersCount = int(playersCount)
		if myPoints.Valid {
			value := int(myPoints.Int64)
			item.MyPoints = &value
		}
		if startedAt.Valid {
			item.StartedAt = &startedAt.Time
		}
		if finishedAt.Valid {
			item.FinishedAt = &finishedAt.Time
		}
		items = append(items, &item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate room history: %w", err)
	}
	return items, nil
}

func (r *PostgresRepository) JoinByCode(ctx context.Context, code string, userID uuid.UUID, displayName string) (*Room, *Player, bool, error) {
	const findRoomQuery = `
		SELECT id,
			quiz_id,
			organizer_id,
			code,
			status,
			current_question_id,
			0 AS players_count,
			started_at,
			finished_at,
			created_at,
			updated_at
		FROM rooms
		WHERE code = $1
		FOR UPDATE
	`
	const insertPlayerQuery = `
		INSERT INTO room_players (room_id, user_id, display_name)
		VALUES ($1, $2, $3)
		ON CONFLICT (room_id, user_id) DO NOTHING
		RETURNING id, room_id, user_id, display_name, joined_at
	`
	const getPlayerQuery = `
		SELECT id, room_id, user_id, display_name, joined_at
		FROM room_players
		WHERE room_id = $1 AND user_id = $2
	`

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, nil, false, fmt.Errorf("begin join room transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	item, err := scanRoom(tx.QueryRow(ctx, findRoomQuery, code))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil, false, ErrNotFound
		}

		return nil, nil, false, err
	}

	if item.Status != StatusWaiting {
		return nil, nil, false, ErrRoomNotJoinable
	}

	var player Player
	err = tx.QueryRow(ctx, insertPlayerQuery, item.ID, userID, displayName).Scan(
		&player.ID,
		&player.RoomID,
		&player.UserID,
		&player.DisplayName,
		&player.JoinedAt,
	)
	created := true
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return nil, nil, false, fmt.Errorf("join room: %w", err)
		}

		created = false
		if err := tx.QueryRow(ctx, getPlayerQuery, item.ID, userID).Scan(
			&player.ID,
			&player.RoomID,
			&player.UserID,
			&player.DisplayName,
			&player.JoinedAt,
		); err != nil {
			return nil, nil, false, fmt.Errorf("get existing room player: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, nil, false, fmt.Errorf("commit join room transaction: %w", err)
	}

	return item, &player, created, nil
}

func (r *PostgresRepository) IsPlayerInRoom(ctx context.Context, roomID, userID uuid.UUID) (bool, error) {
	const query = `
		SELECT EXISTS (
			SELECT 1
			FROM room_players
			WHERE room_id = $1 AND user_id = $2
		)
	`

	var exists bool
	if err := r.pool.QueryRow(ctx, query, roomID, userID).Scan(&exists); err != nil {
		return false, fmt.Errorf("check room player: %w", err)
	}

	return exists, nil
}

func (r *PostgresRepository) ListPlayers(ctx context.Context, roomID uuid.UUID) ([]*Player, error) {
	const query = `
		SELECT id, room_id, user_id, display_name, joined_at
		FROM room_players
		WHERE room_id = $1
		ORDER BY joined_at, display_name
	`

	rows, err := r.pool.Query(ctx, query, roomID)
	if err != nil {
		return nil, fmt.Errorf("list room players: %w", err)
	}
	defer rows.Close()

	items := make([]*Player, 0)
	for rows.Next() {
		item, err := scanPlayer(rows)
		if err != nil {
			return nil, err
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate room players: %w", err)
	}

	return items, nil
}

func (r *PostgresRepository) Cancel(ctx context.Context, id uuid.UUID) error {
	const query = `
		UPDATE rooms
		SET status = $2
		WHERE id = $1 AND status = $3
	`

	result, err := r.pool.Exec(ctx, query, id, StatusCancelled, StatusWaiting)
	if err != nil {
		return fmt.Errorf("cancel room: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrRoomCannotBeCancelled
	}
	return nil
}

func scanRoom(row db.Scanner) (*Room, error) {
	var item Room
	var currentQuestionID uuid.NullUUID
	var startedAt sql.NullTime
	var finishedAt sql.NullTime
	var playersCount int64

	err := row.Scan(
		&item.ID,
		&item.QuizID,
		&item.OrganizerID,
		&item.Code,
		&item.Status,
		&currentQuestionID,
		&playersCount,
		&startedAt,
		&finishedAt,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("scan room: %w", err)
	}
	item.PlayersCount = int(playersCount)

	if currentQuestionID.Valid {
		item.CurrentQuestionID = &currentQuestionID.UUID
	}
	if startedAt.Valid {
		item.StartedAt = &startedAt.Time
	}
	if finishedAt.Valid {
		item.FinishedAt = &finishedAt.Time
	}

	return &item, nil
}

func scanPlayer(row db.Scanner) (*Player, error) {
	var item Player
	if err := row.Scan(&item.ID, &item.RoomID, &item.UserID, &item.DisplayName, &item.JoinedAt); err != nil {
		return nil, fmt.Errorf("scan room player: %w", err)
	}

	return &item, nil
}

func mapPostgresError(err error, action string) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return ErrCodeAlreadyExists
	}

	return fmt.Errorf("%s: %w", action, err)
}
