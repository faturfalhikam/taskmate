package worker

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/bimasaktiproject/taskmate/internal/domain"
	"github.com/bimasaktiproject/taskmate/internal/parser"
	"go.uber.org/zap"
)

// ReminderWorker runs every minute and dispatches due reminders.
type ReminderWorker struct {
	reminderSvc   domain.ReminderService
	taskRepo      domain.TaskRepository
	checklistRepo domain.ChecklistRepository
	gateway       domain.WhatsAppGateway
	groupID     string
	loc         *time.Location
	log         *zap.Logger
	interval    time.Duration
	stop        chan struct{}
}

// New creates a new ReminderWorker.
func New(
	reminderSvc domain.ReminderService,
	taskRepo domain.TaskRepository,
	checklistRepo domain.ChecklistRepository,
	gateway domain.WhatsAppGateway,
	groupID string,
	loc *time.Location,
	interval time.Duration,
	log *zap.Logger,
) *ReminderWorker {
	return &ReminderWorker{
		reminderSvc:   reminderSvc,
		taskRepo:      taskRepo,
		checklistRepo: checklistRepo,
		gateway:       gateway,
		groupID:     groupID,
		loc:         loc,
		log:         log,
		interval:    interval,
		stop:        make(chan struct{}),
	}
}

// Start begins the reminder worker loop (blocking — run in a goroutine).
func (w *ReminderWorker) Start() {
	w.log.Info("reminder worker started", zap.Duration("interval", w.interval))
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			w.run()
		case <-w.stop:
			w.log.Info("reminder worker stopped")
			return
		}
	}
}

// Stop signals the worker to stop gracefully.
func (w *ReminderWorker) Stop() {
	close(w.stop)
}

func (w *ReminderWorker) run() {
	ctx, cancel := context.WithTimeout(context.Background(), 55*time.Second)
	defer cancel()

	now := time.Now()

	// Process reminder records that are due
	if err := w.reminderSvc.ProcessDue(ctx); err != nil {
		w.log.Error("reminder worker: process due failed", zap.Error(err))
	}

	// Process daily checklists that are due
	w.processDueChecklists(ctx, now)

	// Proactive push: notify tasks due within next 30 minutes
	w.pushUpcomingReminders(ctx, now)
}

func (w *ReminderWorker) processDueChecklists(ctx context.Context, now time.Time) {
	dayOfWeek := strings.ToLower(now.In(w.loc).Weekday().String()) // e.g., "monday"
	
	checklists, err := w.checklistRepo.ListDue(ctx, dayOfWeek)
	if err != nil {
		w.log.Error("reminder worker: list due checklists failed", zap.Error(err))
		return
	}
	
	for _, c := range checklists {
		// Send notification
		msg := fmt.Sprintf("✅ *Daily Checklist Reminder*\n\nJangan lupa:\n* %s *\n\nBalas dengan `/done %s` jika sudah selesai.", c.Title, c.ID.String())
		
		if err := w.gateway.SendMessage(ctx, w.groupID, msg); err != nil {
			w.log.Error("reminder worker: send checklist reminder failed", zap.Error(err), zap.String("checklist_id", c.ID.String()))
			continue
		}
		
		w.log.Info("reminder worker: sent checklist reminder", zap.String("checklist_id", c.ID.String()))
		
		// Mark as reminded today
		if _, err := w.checklistRepo.MarkReminded(ctx, c.ID); err != nil {
			w.log.Error("reminder worker: mark checklist reminded failed", zap.Error(err), zap.String("checklist_id", c.ID.String()))
		}
	}
}

// pushUpcomingReminders sends a WhatsApp notification for tasks due within 30 min.
func (w *ReminderWorker) pushUpcomingReminders(ctx context.Context, now time.Time) {
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, w.loc)
	todayEnd := todayStart.Add(24 * time.Hour)

	todayTasks, err := w.taskRepo.ListDueToday(ctx, todayStart, todayEnd)
	if err != nil {
		w.log.Error("reminder worker: list today tasks failed", zap.Error(err))
		return
	}

	for _, t := range todayTasks {
		if t.DueAt == nil {
			continue
		}
		timeUntilDue := t.DueAt.Sub(now)
		// Notify when due in 30 minutes (±1 min window to avoid double-send)
		if timeUntilDue >= 29*time.Minute && timeUntilDue <= 31*time.Minute {
			msg := parser.FormatReminderMessage(t, w.loc)
			if err := w.gateway.SendMessage(ctx, w.groupID, msg); err != nil {
				w.log.Error("reminder worker: send message failed",
					zap.Error(err),
					zap.String("task_id", t.ID.String()),
				)
			} else {
				w.log.Info("reminder worker: sent 30-min reminder",
					zap.String("task_id", t.ID.String()),
					zap.String("title", t.Title),
				)
			}
		}
	}
}
