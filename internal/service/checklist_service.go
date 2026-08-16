package service

import (
	"context"

	"github.com/bimasaktiproject/taskmate/internal/domain"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type checklistService struct {
	repo domain.ChecklistRepository
	log  *zap.Logger
}

func NewChecklistService(repo domain.ChecklistRepository, log *zap.Logger) domain.ChecklistService {
	return &checklistService{repo: repo, log: log}
}

func (s *checklistService) CreateChecklist(ctx context.Context, input domain.CreateChecklistInput) (*domain.Checklist, error) {
	s.log.Info("creating checklist", zap.String("title", input.Title))
	return s.repo.Create(ctx, input)
}

func (s *checklistService) GetChecklist(ctx context.Context, id uuid.UUID) (*domain.Checklist, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *checklistService) ProcessDue(ctx context.Context) error {
	// Processing is handled by the worker directly since it needs to send WhatsApp messages.
	// We can leave this empty or remove it from the interface, but keeping it to align with ReminderService
	return nil
}

func (s *checklistService) CompleteChecklist(ctx context.Context, id uuid.UUID) (*domain.Checklist, error) {
	s.log.Info("completing checklist for today", zap.String("id", id.String()))
	return s.repo.Complete(ctx, id)
}
