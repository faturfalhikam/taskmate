package service

import (
	"context"
	"fmt"
	"time"

	"github.com/bimasaktiproject/taskmate/internal/domain"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type reminderService struct {
	reminderRepo domain.ReminderRepository
	loc          *time.Location
	log          *zap.Logger
}

// NewReminderService creates a new ReminderService.
func NewReminderService(reminderRepo domain.ReminderRepository, loc *time.Location, log *zap.Logger) domain.ReminderService {
	return &reminderService{
		reminderRepo: reminderRepo,
		loc:          loc,
		log:          log,
	}
}

// CreateForTask creates a reminder for a newly created task.
// If the task has a due date, schedule the first reminder 1 hour before due.
// Otherwise, do not create a task-level reminder (global reminders handle it).
func (s *reminderService) CreateForTask(ctx context.Context, task *domain.Task) error {
	var next *time.Time

	if task.DueAt != nil {
		// Remind 1 hour before due date
		t := task.DueAt.Add(-1 * time.Hour)
		// If that's in the past, remind in 10 minutes
		if t.Before(time.Now()) {
			t = time.Now().Add(10 * time.Minute)
		}
		next = &t
	}

	_, err := s.reminderRepo.Create(ctx, task.ID, next)
	if err != nil {
		return fmt.Errorf("reminderService.CreateForTask: %w", err)
	}

	s.log.Info("reminder created", zap.String("task_id", task.ID.String()))
	return nil
}

// ProcessDue is called by the worker every minute to send due reminders.
func (s *reminderService) ProcessDue(ctx context.Context) error {
	now := time.Now()
	dueReminders, err := s.reminderRepo.ListDue(ctx, now)
	if err != nil {
		return fmt.Errorf("reminderService.ProcessDue: %w", err)
	}

	for _, dr := range dueReminders {
		if err := s.processOne(ctx, dr, now); err != nil {
			s.log.Error("failed to process reminder",
				zap.Error(err),
				zap.String("reminder_id", dr.ID.String()),
				zap.String("task_id", dr.TaskID.String()),
			)
		}
	}
	return nil
}

func (s *reminderService) processOne(ctx context.Context, dr *domain.DueReminder, now time.Time) error {
	// Check overdue daily limit: max 1 reminder per day for overdue tasks
	if dr.TaskDueAt != nil && dr.TaskDueAt.Before(now) {
		if dr.LastReminder != nil {
			lastLocal := dr.LastReminder.In(s.loc)
			nowLocal := now.In(s.loc)
			if lastLocal.Year() == nowLocal.Year() && lastLocal.Month() == nowLocal.Month() && lastLocal.Day() == nowLocal.Day() {
				s.log.Debug("skipping overdue reminder (already sent today)",
					zap.String("task_id", dr.TaskID.String()),
				)
				// Push next reminder to tomorrow 09:00
				nextDay := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day()+1, 9, 0, 0, 0, s.loc)
				_, _ = s.reminderRepo.Update(ctx, dr.ID, &nextDay, dr.LastReminder)
				return nil
			}
		}
	}

	// Update: set last_reminder = now, schedule next based on type
	lastReminder := now
	nextReminder := s.calcNextReminder(dr, now)

	if _, err := s.reminderRepo.Update(ctx, dr.ID, nextReminder, &lastReminder); err != nil {
		return fmt.Errorf("update reminder: %w", err)
	}

	s.log.Info("reminder due, notification queued",
		zap.String("task_id", dr.TaskID.String()),
		zap.String("task_title", dr.TaskTitle),
	)
	return nil
}

// calcNextReminder determines when the next reminder should fire.
func (s *reminderService) calcNextReminder(dr *domain.DueReminder, now time.Time) *time.Time {
	nowLocal := now.In(s.loc)

	if dr.TaskDueAt != nil && dr.TaskDueAt.After(now) {
		// Task not yet overdue: remind again in 30 min if due soon, else 1 hour before due
		timeToDue := dr.TaskDueAt.Sub(now)
		if timeToDue < 2*time.Hour {
			next := now.Add(30 * time.Minute)
			return &next
		}
		next := dr.TaskDueAt.Add(-30 * time.Minute)
		return &next
	}

	// Overdue: remind next day at 09:00
	tomorrow := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day()+1, 9, 0, 0, 0, s.loc)
	return &tomorrow
}

// DeactivateForTask deactivates all reminders for a task.
func (s *reminderService) DeactivateForTask(ctx context.Context, taskID uuid.UUID) error {
	return s.reminderRepo.DeactivateByTaskID(ctx, taskID)
}
