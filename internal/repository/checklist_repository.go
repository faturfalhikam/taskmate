package repository

import (
	"context"
	"time"

	"github.com/bimasaktiproject/taskmate/database/sqlc"
	"github.com/bimasaktiproject/taskmate/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type checklistRepository struct {
	q *sqlcdb.Queries
}

func NewChecklistRepository(q *sqlcdb.Queries) domain.ChecklistRepository {
	return &checklistRepository{q: q}
}

func (r *checklistRepository) Create(ctx context.Context, input domain.CreateChecklistInput) (*domain.Checklist, error) {
	// ExecuteTime should be mapped to pgtype.Time
	// For simplicity, we create a pgtype.Time from time.Time
	execTime := pgtype.Time{
		Microseconds: int64(input.ExecuteTime.Hour()*3600000000 + input.ExecuteTime.Minute()*60000000 + input.ExecuteTime.Second()*1000000),
		Valid:        true,
	}

	res, err := r.q.CreateChecklist(ctx, sqlcdb.CreateChecklistParams{
		Title:          input.Title,
		DayOfWeek:      input.DayOfWeek,
		ExecuteTime:    execTime,
		ReminderOffset: input.ReminderOffset,
	})
	if err != nil {
		return nil, err
	}

	return toDomainChecklist(&res), nil
}

func (r *checklistRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Checklist, error) {
	res, err := r.q.GetChecklist(ctx, id)
	if err != nil {
		return nil, err
	}
	return toDomainChecklist(&res), nil
}

func (r *checklistRepository) ListDue(ctx context.Context, day string) ([]*domain.Checklist, error) {
	rows, err := r.q.ListDueChecklists(ctx, day)
	if err != nil {
		return nil, err
	}
	
	var checklists []*domain.Checklist
	for _, row := range rows {
		checklists = append(checklists, toDomainChecklist(&row))
	}
	return checklists, nil
}

func (r *checklistRepository) MarkReminded(ctx context.Context, id uuid.UUID) (*domain.Checklist, error) {
	res, err := r.q.MarkChecklistReminded(ctx, id)
	if err != nil {
		return nil, err
	}
	return toDomainChecklist(&res), nil
}

func (r *checklistRepository) Complete(ctx context.Context, id uuid.UUID) (*domain.Checklist, error) {
	res, err := r.q.CompleteChecklist(ctx, id)
	if err != nil {
		return nil, err
	}
	return toDomainChecklist(&res), nil
}

func (r *checklistRepository) Deactivate(ctx context.Context, id uuid.UUID) error {
	return r.q.DeactivateChecklist(ctx, id)
}

func toDomainChecklist(c *sqlcdb.Checklist) *domain.Checklist {
	if c == nil {
		return nil
	}
	
	var lastReminded, lastCompleted *time.Time
	
	if c.LastRemindedDate.Valid {
		t := c.LastRemindedDate.Time
		lastReminded = &t
	}
	if c.LastCompletedDate.Valid {
		t := c.LastCompletedDate.Time
		lastCompleted = &t
	}
	
	return &domain.Checklist{
		ID:                c.ID,
		Title:             c.Title,
		DayOfWeek:         c.DayOfWeek,
		// Microseconds to time.Time
		ExecuteTime:       time.UnixMicro(c.ExecuteTime.Microseconds).UTC(), 
		ReminderOffset:    c.ReminderOffset,
		LastRemindedDate:  lastReminded,
		LastCompletedDate: lastCompleted,
		IsActive:          c.IsActive,
		CreatedAt:         c.CreatedAt.Time,
		UpdatedAt:         c.UpdatedAt.Time,
	}
}
