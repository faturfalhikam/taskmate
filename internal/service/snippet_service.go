package service

import (
	"context"
	"fmt"

	"github.com/bimasaktiproject/taskmate/internal/domain"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type snippetService struct {
	repo domain.SnippetRepository
	log  *zap.Logger
}

// NewSnippetService creates a new SnippetService.
func NewSnippetService(repo domain.SnippetRepository, log *zap.Logger) domain.SnippetService {
	return &snippetService{repo: repo, log: log}
}

func (s *snippetService) Save(ctx context.Context, input domain.CreateSnippetInput) (*domain.Snippet, error) {
	if input.Title == "" {
		return nil, fmt.Errorf("judul tidak boleh kosong")
	}
	if input.Content == "" {
		return nil, fmt.Errorf("isi tidak boleh kosong")
	}
	snip, err := s.repo.Create(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("snippetService.Save: %w", err)
	}
	s.log.Info("snippet saved",
		zap.String("id", snip.ID.String()),
		zap.String("category", string(snip.Category)),
		zap.String("title", snip.Title),
	)
	return snip, nil
}

func (s *snippetService) Get(ctx context.Context, id uuid.UUID) (*domain.Snippet, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *snippetService) Search(ctx context.Context, category domain.SnippetCategory, query string) ([]*domain.Snippet, error) {
	if query == "" {
		return nil, fmt.Errorf("kata kunci pencarian tidak boleh kosong")
	}
	return s.repo.Search(ctx, category, query)
}

func (s *snippetService) ListAll(ctx context.Context) ([]*domain.Snippet, error) {
	return s.repo.ListAll(ctx)
}

func (s *snippetService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}
