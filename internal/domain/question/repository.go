package question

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
	"quiz-backend/internal/domain/category"
)

var (
	ErrNotFound              = errors.New("question not found")
	ErrQuizNotFound          = errors.New("quiz not found")
	ErrCategoryNotLinked     = errors.New("category is not linked to quiz")
	ErrPositionAlreadyExists = errors.New("position already exists")
)

type Repository interface {
	GetQuizAccess(ctx context.Context, quizID uuid.UUID) (*QuizAccess, error)
	Create(ctx context.Context, item *Question) error
	ListByQuizID(ctx context.Context, quizID uuid.UUID) ([]*Question, error)
	GetByID(ctx context.Context, id uuid.UUID) (*Question, error)
	Update(ctx context.Context, item *Question, replaceOptions bool) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) GetQuizAccess(ctx context.Context, quizID uuid.UUID) (*QuizAccess, error) {
	const query = `
		SELECT organizer_id, status
		FROM quizzes
		WHERE id = $1
	`

	var access QuizAccess
	err := r.pool.QueryRow(ctx, query, quizID).Scan(&access.OrganizerID, &access.Status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrQuizNotFound
		}

		return nil, fmt.Errorf("get quiz access: %w", err)
	}

	return &access, nil
}

func (r *PostgresRepository) Create(ctx context.Context, item *Question) error {
	const query = `
		INSERT INTO questions (quiz_id, category_id, text, image_url, type, time_limit_seconds, position, points)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at, updated_at
	`

	return db.InTx(ctx, r.pool, "create question", func(tx pgx.Tx) error {
		if err := loadLinkedCategory(ctx, tx, item); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, query, item.QuizID, item.CategoryID, item.Text, item.ImageURL,
			item.Type, item.TimeLimitSeconds, item.Position, item.Points).Scan(
			&item.ID, &item.CreatedAt, &item.UpdatedAt,
		)
		if err != nil {
			return mapPostgresError(err, "create question")
		}
		if err := insertOptions(ctx, tx, item.ID, item.Options); err != nil {
			return err
		}
		return loadQuestionDetails(ctx, tx, []*Question{item})
	})
}

func (r *PostgresRepository) ListByQuizID(ctx context.Context, quizID uuid.UUID) ([]*Question, error) {
	const query = `
		SELECT q.id, q.quiz_id, q.category_id, q.text, q.image_url, q.type,
			q.time_limit_seconds, q.position, q.points, q.created_at, q.updated_at, c.name
		FROM questions q
		LEFT JOIN categories c ON c.id = q.category_id
		WHERE q.quiz_id = $1
		ORDER BY q.position
	`

	rows, err := r.pool.Query(ctx, query, quizID)
	if err != nil {
		return nil, fmt.Errorf("list questions: %w", err)
	}
	defer rows.Close()

	items := make([]*Question, 0)
	for rows.Next() {
		item, err := scanQuestion(rows)
		if err != nil {
			return nil, err
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate questions: %w", err)
	}

	if err := loadQuestionDetails(ctx, r.pool, items); err != nil {
		return nil, err
	}

	return items, nil
}

func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*Question, error) {
	const query = `
		SELECT q.id, q.quiz_id, q.category_id, q.text, q.image_url, q.type,
			q.time_limit_seconds, q.position, q.points, q.created_at, q.updated_at, c.name
		FROM questions q
		LEFT JOIN categories c ON c.id = q.category_id
		WHERE q.id = $1
	`

	item, err := scanQuestion(r.pool.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}

		return nil, err
	}

	if err := loadQuestionDetails(ctx, r.pool, []*Question{item}); err != nil {
		return nil, err
	}

	return item, nil
}

func (r *PostgresRepository) Update(ctx context.Context, item *Question, replaceOptions bool) error {
	const query = `
		UPDATE questions
		SET category_id = $2,
			text = $3,
			image_url = $4,
			type = $5,
			time_limit_seconds = $6,
			position = $7,
			points = $8
		WHERE id = $1
		RETURNING updated_at
	`

	return db.InTx(ctx, r.pool, "update question", func(tx pgx.Tx) error {
		if err := loadLinkedCategory(ctx, tx, item); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, query, item.ID, item.CategoryID, item.Text, item.ImageURL,
			item.Type, item.TimeLimitSeconds, item.Position, item.Points).Scan(&item.UpdatedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return mapPostgresError(err, "update question")
		}
		if replaceOptions {
			if _, err := tx.Exec(ctx, `DELETE FROM answer_options WHERE question_id = $1`, item.ID); err != nil {
				return fmt.Errorf("delete answer options: %w", err)
			}
			if err := insertOptions(ctx, tx, item.ID, item.Options); err != nil {
				return err
			}
		}
		return loadQuestionDetails(ctx, tx, []*Question{item})
	})
}

func (r *PostgresRepository) Delete(ctx context.Context, id uuid.UUID) error {
	const query = `DELETE FROM questions WHERE id = $1`

	commandTag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete question: %w", err)
	}

	if commandTag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func scanQuestion(row db.Scanner) (*Question, error) {
	var item Question
	var categoryID uuid.NullUUID
	var categoryName sql.NullString
	var imageURL sql.NullString
	var timeLimit sql.NullInt32

	err := row.Scan(
		&item.ID,
		&item.QuizID,
		&categoryID,
		&item.Text,
		&imageURL,
		&item.Type,
		&timeLimit,
		&item.Position,
		&item.Points,
		&item.CreatedAt,
		&item.UpdatedAt,
		&categoryName,
	)
	if err != nil {
		return nil, fmt.Errorf("scan question: %w", err)
	}

	if categoryID.Valid {
		item.CategoryID = &categoryID.UUID
		item.Category = &category.Category{ID: categoryID.UUID, Name: categoryName.String}
	}
	if imageURL.Valid {
		item.ImageURL = &imageURL.String
	}
	if timeLimit.Valid {
		value := int(timeLimit.Int32)
		item.TimeLimitSeconds = &value
	}

	return &item, nil
}

func loadLinkedCategory(ctx context.Context, executor db.Executor, item *Question) error {
	if item.CategoryID == nil {
		item.Category = nil
		return nil
	}

	const query = `
		SELECT c.name
		FROM quiz_categories qc
		JOIN categories c ON c.id = qc.category_id
		WHERE qc.quiz_id = $1 AND qc.category_id = $2
	`

	var name string
	if err := executor.QueryRow(ctx, query, item.QuizID, *item.CategoryID).Scan(&name); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrCategoryNotLinked
		}
		return fmt.Errorf("check quiz category: %w", err)
	}
	item.Category = &category.Category{ID: *item.CategoryID, Name: name}
	return nil
}

func insertOptions(ctx context.Context, executor db.Executor, questionID uuid.UUID, options []AnswerOption) error {
	const query = `
		INSERT INTO answer_options (question_id, text, is_correct, position)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`

	for index := range options {
		options[index].QuestionID = questionID
		err := executor.QueryRow(
			ctx,
			query,
			questionID,
			options[index].Text,
			options[index].IsCorrect,
			options[index].Position,
		).Scan(&options[index].ID)
		if err != nil {
			return mapPostgresError(err, "insert answer option")
		}
	}

	return nil
}

func loadQuestionDetails(ctx context.Context, executor db.Executor, questions []*Question) error {
	if len(questions) == 0 {
		return nil
	}

	questionIDs := make([]uuid.UUID, 0, len(questions))
	questionByID := make(map[uuid.UUID]*Question, len(questions))

	for _, item := range questions {
		item.Options = make([]AnswerOption, 0)
		questionIDs = append(questionIDs, item.ID)
		questionByID[item.ID] = item
	}

	return loadOptions(ctx, executor, questionIDs, questionByID)
}

func loadOptions(ctx context.Context, executor db.Executor, questionIDs []uuid.UUID, questionByID map[uuid.UUID]*Question) error {
	const query = `
		SELECT id, question_id, text, is_correct, position
		FROM answer_options
		WHERE question_id = ANY($1)
		ORDER BY position
	`

	rows, err := executor.Query(ctx, query, questionIDs)
	if err != nil {
		return fmt.Errorf("load answer options: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var item AnswerOption
		if err := rows.Scan(&item.ID, &item.QuestionID, &item.Text, &item.IsCorrect, &item.Position); err != nil {
			return fmt.Errorf("scan answer option: %w", err)
		}

		if question, ok := questionByID[item.QuestionID]; ok {
			question.Options = append(question.Options, item)
		}
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate answer options: %w", err)
	}

	return nil
}

func mapPostgresError(err error, action string) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return ErrPositionAlreadyExists
	}

	return fmt.Errorf("%s: %w", action, err)
}
