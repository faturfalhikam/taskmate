package service

import (
	"context"
	"fmt"
	"time"

	"github.com/bimasaktiproject/taskmate/internal/domain"
	"github.com/bimasaktiproject/taskmate/internal/parser"
	"go.uber.org/zap"
)

type notificationService struct {
	taskSvc domain.TaskService
	gateway domain.WhatsAppGateway
	groupID string
	loc     *time.Location
	log     *zap.Logger
}

// NewNotificationService creates a new NotificationService.
func NewNotificationService(
	taskSvc domain.TaskService,
	gateway domain.WhatsAppGateway,
	groupID string,
	loc *time.Location,
	log *zap.Logger,
) domain.NotificationService {
	return &notificationService{
		taskSvc: taskSvc,
		gateway: gateway,
		groupID: groupID,
		loc:     loc,
		log:     log,
	}
}

// SendDailyBriefing sends the 08:30 morning briefing.
func (s *notificationService) SendDailyBriefing(ctx context.Context) error {
	todayTasks, err := s.taskSvc.GetTodayTasks(ctx)
	if err != nil {
		return fmt.Errorf("notifSvc.DailyBriefing: get today tasks: %w", err)
	}

	overdueTasks, err := s.taskSvc.GetOverdueTasks(ctx)
	if err != nil {
		return fmt.Errorf("notifSvc.DailyBriefing: get overdue tasks: %w", err)
	}

	text := parser.FormatDailyBriefing(todayTasks, overdueTasks, s.loc)
	return s.SendMessage(ctx, text)
}

// SendAfternoonReminder sends the 14:00 reminder for pending tasks.
func (s *notificationService) SendAfternoonReminder(ctx context.Context) error {
	// Ambil semua task belum selesai, bukan hanya yang due hari ini
	pendingTasks, err := s.taskSvc.GetPendingTasks(ctx)
	if err != nil {
		return fmt.Errorf("notifSvc.AfternoonReminder: %w", err)
	}

	if len(pendingTasks) == 0 {
		s.log.Info("afternoon reminder: no pending tasks, skipping")
		return nil
	}

	text := parser.FormatTaskList("REMINDER SIANG", pendingTasks, s.loc)
	return s.SendMessage(ctx, text)
}

// SendEndOfDaySummary sends the 16:30 end-of-day summary.
func (s *notificationService) SendEndOfDaySummary(ctx context.Context) error {
	// Ambil semua task belum selesai, bukan hanya yang due hari ini
	pending, err := s.taskSvc.GetPendingTasks(ctx)
	if err != nil {
		return fmt.Errorf("notifSvc.EndOfDay: get pending tasks: %w", err)
	}

	overdue, err := s.taskSvc.GetOverdueTasks(ctx)
	if err != nil {
		return fmt.Errorf("notifSvc.EndOfDay: get overdue: %w", err)
	}

	doneCount, err := s.taskSvc.GetSummary(ctx)
	if err != nil {
		return fmt.Errorf("notifSvc.EndOfDay: get summary: %w", err)
	}

	text := parser.FormatEndOfDay(pending, overdue, doneCount.DoneWeek, s.loc)
	return s.SendMessage(ctx, text)
}

// SendMessage sends a message to the configured group.
func (s *notificationService) SendMessage(ctx context.Context, text string) error {
	if err := s.gateway.SendMessage(ctx, s.groupID, text); err != nil {
		s.log.Error("failed to send message", zap.Error(err))
		return err
	}
	return nil
}
