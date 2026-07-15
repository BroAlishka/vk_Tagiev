package quiz

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"quiz-backend/internal/db"
	"quiz-backend/internal/domain/category"
)

var (
	ErrNotFound         = errors.New("quiz not found")
	ErrCategoryNotFound = errors.New("category not found")
)

type Repository interface {
	Create(ctx context.Context, quiz *Quiz, categoryIDs []uuid.UUID) error
	ListByOrganizerID(ctx context.Context, organizerID uuid.UUID) ([]*Quiz, error)
	GetByID(ctx context.Context, id uuid.UUID) (*Quiz, error)
	Update(ctx context.Context, quiz *Quiz, categoryIDs *[]uuid.UUID) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) Create(ctx context.Context, quiz *Quiz, categoryIDs []uuid.UUID) error {
	const query = `
		INSERT INTO quizzes (organizer_id, title, description, default_time_limit_seconds)
		VALUES ($1, $2, $3, $4)
		RETURNING id, status, created_at, updated_at
	`

	return db.InTx(ctx, r.pool, "create quiz", func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, query, quiz.OrganizerID, quiz.Title, quiz.Description,
			quiz.DefaultTimeLimitSeconds).Scan(
			&quiz.ID, &quiz.Status, &quiz.CreatedAt, &quiz.UpdatedAt,
		); err != nil {
			return fmt.Errorf("create quiz: %w", err)
		}
		if err := replaceQuizCategories(ctx, tx, quiz.ID, categoryIDs); err != nil {
			return err
		}
		return loadCategoriesForQuizzes(ctx, tx, []*Quiz{quiz})
	})
}

func (r *PostgresRepository) ListByOrganizerID(ctx context.Context, organizerID uuid.UUID) ([]*Quiz, error) {
	const query = `
		SELECT id, organizer_id, title, description, status, default_time_limit_seconds, created_at, updated_at
		FROM quizzes
		WHERE organizer_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.pool.Query(ctx, query, organizerID)
	if err != nil {
		return nil, fmt.Errorf("list quizzes: %w", err)
	}
	defer rows.Close()

	quizzes := make([]*Quiz, 0)
	for rows.Next() {
		item, err := scanQuiz(rows)
		if err != nil {
			return nil, err
		}

		quizzes = append(quizzes, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate quizzes: %w", err)
	}

	if err := loadCategoriesForQuizzes(ctx, r.pool, quizzes); err != nil {
		return nil, err
	}

	return quizzes, nil
}

func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*Quiz, error) {
	const query = `
		SELECT id, organizer_id, title, description, status, default_time_limit_seconds, created_at, updated_at
		FROM quizzes
		WHERE id = $1
	`

	quiz, err := scanQuiz(r.pool.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}

		return nil, err
	}

	if err := loadCategoriesForQuizzes(ctx, r.pool, []*Quiz{quiz}); err != nil {
		return nil, err
	}

	return quiz, nil
}

func (r *PostgresRepository) Update(ctx context.Context, quiz *Quiz, categoryIDs *[]uuid.UUID) error {
	const query = `
		UPDATE quizzes
		SET title = $2,
			description = $3,
			status = $4,
			default_time_limit_seconds = $5
		WHERE id = $1
		RETURNING updated_at
	`

	return db.InTx(ctx, r.pool, "update quiz", func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, query, quiz.ID, quiz.Title, quiz.Description, quiz.Status,
			quiz.DefaultTimeLimitSeconds).Scan(&quiz.UpdatedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("update quiz: %w", err)
		}
		if categoryIDs != nil {
			if err := replaceQuizCategories(ctx, tx, quiz.ID, *categoryIDs); err != nil {
				return err
			}
		}
		return loadCategoriesForQuizzes(ctx, tx, []*Quiz{quiz})
	})
}

func (r *PostgresRepository) Delete(ctx context.Context, id uuid.UUID) error {
	const query = `DELETE FROM quizzes WHERE id = $1`

	commandTag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete quiz: %w", err)
	}

	if commandTag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func scanQuiz(row db.Scanner) (*Quiz, error) {
	var item Quiz
	var description sql.NullString

	err := row.Scan(
		&item.ID,
		&item.OrganizerID,
		&item.Title,
		&description,
		&item.Status,
		&item.DefaultTimeLimitSeconds,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("scan quiz: %w", err)
	}

	if description.Valid {
		item.Description = &description.String
	}

	return &item, nil
}

func replaceQuizCategories(ctx context.Context, executor db.Executor, quizID uuid.UUID, categoryIDs []uuid.UUID) error {
	normalizedIDs := uniqueUUIDs(categoryIDs)
	if err := ensureCategoriesExist(ctx, executor, normalizedIDs); err != nil {
		return err
	}

	const deleteQuery = `DELETE FROM quiz_categories WHERE quiz_id = $1`
	if _, err := executor.Exec(ctx, deleteQuery, quizID); err != nil {
		return fmt.Errorf("delete quiz categories: %w", err)
	}

	const insertQuery = `
		INSERT INTO quiz_categories (quiz_id, category_id)
		VALUES ($1, $2)
	`
	for _, categoryID := range normalizedIDs {
		if _, err := executor.Exec(ctx, insertQuery, quizID, categoryID); err != nil {
			return fmt.Errorf("insert quiz category: %w", err)
		}
	}

	return nil
}

func ensureCategoriesExist(ctx context.Context, executor db.Executor, categoryIDs []uuid.UUID) error {
	if len(categoryIDs) == 0 {
		return nil
	}

	const query = `SELECT COUNT(*) FROM categories WHERE id = ANY($1)`

	var count int
	if err := executor.QueryRow(ctx, query, categoryIDs).Scan(&count); err != nil {
		return fmt.Errorf("count categories: %w", err)
	}

	if count != len(categoryIDs) {
		return ErrCategoryNotFound
	}

	return nil
}

func loadCategoriesForQuizzes(ctx context.Context, executor db.Executor, quizzes []*Quiz) error {
	if len(quizzes) == 0 {
		return nil
	}

	quizIDs := make([]uuid.UUID, 0, len(quizzes))
	byID := make(map[uuid.UUID]*Quiz, len(quizzes))
	for _, item := range quizzes {
		item.Categories = make([]category.Category, 0)
		quizIDs = append(quizIDs, item.ID)
		byID[item.ID] = item
	}

	const query = `
		SELECT qc.quiz_id, c.id, c.name
		FROM quiz_categories qc
		JOIN categories c ON c.id = qc.category_id
		WHERE qc.quiz_id = ANY($1)
		ORDER BY c.name
	`

	rows, err := executor.Query(ctx, query, quizIDs)
	if err != nil {
		return fmt.Errorf("load quiz categories: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var quizID uuid.UUID
		var item category.Category
		if err := rows.Scan(&quizID, &item.ID, &item.Name); err != nil {
			return fmt.Errorf("scan quiz category: %w", err)
		}

		if quiz, ok := byID[quizID]; ok {
			quiz.Categories = append(quiz.Categories, item)
		}
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate quiz categories: %w", err)
	}

	return nil
}

func uniqueUUIDs(ids []uuid.UUID) []uuid.UUID {
	result := make([]uuid.UUID, 0, len(ids))
	seen := make(map[uuid.UUID]struct{}, len(ids))

	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}

		seen[id] = struct{}{}
		result = append(result, id)
	}

	return result
}
