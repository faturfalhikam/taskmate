package repository

import (
	"context"
	"fmt"

	"github.com/bimasaktiproject/taskmate/internal/domain"
	apperrors "github.com/bimasaktiproject/taskmate/pkg/errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type snippetRepository struct {
	db  *pgxpool.Pool
	log *zap.Logger
}

// NewSnippetRepository creates a new SnippetRepository backed by PostgreSQL.
func NewSnippetRepository(db *pgxpool.Pool, log *zap.Logger) domain.SnippetRepository {
	return &snippetRepository{db: db, log: log}
}

func (r *snippetRepository) Create(ctx context.Context, input domain.CreateSnippetInput) (*domain.Snippet, error) {
	const q = `
		INSERT INTO snippets (category, title, content)
		VALUES ($1::text::snippet_category, $2, $3)
		RETURNING id, category, title, content, created_at, updated_at`

	s := &domain.Snippet{}
	err := r.db.QueryRow(ctx, q, string(input.Category), input.Title, input.Content).Scan(
		&s.ID, &s.Category, &s.Title, &s.Content, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("snippetRepo.Create: %w", err)
	}
	return s, nil
}

func (r *snippetRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Snippet, error) {
	const q = `SELECT id, category, title, content, created_at, updated_at FROM snippets WHERE id = $1`

	s := &domain.Snippet{}
	err := r.db.QueryRow(ctx, q, id).Scan(
		&s.ID, &s.Category, &s.Title, &s.Content, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperrors.NotFound("snippet")
		}
		return nil, fmt.Errorf("snippetRepo.GetByID: %w", err)
	}
	return s, nil
}

// Search does case-insensitive search on title and content within a category.
func (r *snippetRepository) Search(ctx context.Context, category domain.SnippetCategory, query string) ([]*domain.Snippet, error) {
	const q = `
		SELECT id, category, title, content, created_at, updated_at
		FROM snippets
		WHERE category = $1::text::snippet_category
		  AND (title ILIKE $2 OR content ILIKE $2)
		ORDER BY created_at DESC
		LIMIT 20`

	pattern := "%" + query + "%"
	rows, err := r.db.Query(ctx, q, string(category), pattern)
	if err != nil {
		return nil, fmt.Errorf("snippetRepo.Search: %w", err)
	}
	defer rows.Close()

	var snippets []*domain.Snippet
	for rows.Next() {
		s := &domain.Snippet{}
		if err := rows.Scan(&s.ID, &s.Category, &s.Title, &s.Content, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		snippets = append(snippets, s)
	}
	return snippets, rows.Err()
}

func (r *snippetRepository) ListAll(ctx context.Context) ([]*domain.Snippet, error) {
	const q = `
		SELECT id, category, title, content, created_at, updated_at
		FROM snippets
		ORDER BY created_at DESC
		LIMIT 50`

	rows, err := r.db.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("snippetRepo.ListAll: %w", err)
	}
	defer rows.Close()

	var snippets []*domain.Snippet
	for rows.Next() {
		s := &domain.Snippet{}
		if err := rows.Scan(&s.ID, &s.Category, &s.Title, &s.Content, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		snippets = append(snippets, s)
	}
	return snippets, rows.Err()
}

func (r *snippetRepository) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM snippets WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("snippetRepo.Delete: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("snippet")
	}
	return nil
}
