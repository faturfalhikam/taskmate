package scheduler

import (
	"context"
	"fmt"
	"time"

	"github.com/bimasaktiproject/taskmate/internal/config"
	"github.com/bimasaktiproject/taskmate/internal/domain"
	"go.uber.org/zap"
)

// DailyScheduler triggers scheduled notifications at fixed times of day.
type DailyScheduler struct {
	notifSvc domain.NotificationService
	cfg      config.ReminderConfig
	loc      *time.Location
	log      *zap.Logger
	stop     chan struct{}
}

// New creates a new DailyScheduler.
func New(
	notifSvc domain.NotificationService,
	cfg config.ReminderConfig,
	loc *time.Location,
	log *zap.Logger,
) *DailyScheduler {
	return &DailyScheduler{
		notifSvc: notifSvc,
		cfg:      cfg,
		loc:      loc,
		log:      log,
		stop:     make(chan struct{}),
	}
}

// Start runs the scheduler in a blocking loop (call in goroutine).
func (s *DailyScheduler) Start() {
	s.log.Info("daily scheduler started",
		zap.String("morning", s.cfg.MorningTime),
		zap.String("afternoon", s.cfg.AfternoonTime),
		zap.String("evening", s.cfg.EveningTime),
	)

	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.check()
		case <-s.stop:
			s.log.Info("daily scheduler stopped")
			return
		}
	}
}

// Stop signals the scheduler to stop.
func (s *DailyScheduler) Stop() {
	close(s.stop)
}

func (s *DailyScheduler) check() {
	now := time.Now().In(s.loc)
	currentHHMM := fmt.Sprintf("%02d:%02d", now.Hour(), now.Minute())

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	switch currentHHMM {
	case s.cfg.MorningTime:
		s.log.Info("scheduler: triggering daily briefing")
		if err := s.notifSvc.SendDailyBriefing(ctx); err != nil {
			s.log.Error("scheduler: daily briefing failed", zap.Error(err))
		}
	case s.cfg.AfternoonTime:
		s.log.Info("scheduler: triggering afternoon reminder")
		if err := s.notifSvc.SendAfternoonReminder(ctx); err != nil {
			s.log.Error("scheduler: afternoon reminder failed", zap.Error(err))
		}
	case s.cfg.EveningTime:
		s.log.Info("scheduler: triggering end-of-day summary")
		if err := s.notifSvc.SendEndOfDaySummary(ctx); err != nil {
			s.log.Error("scheduler: end-of-day summary failed", zap.Error(err))
		}
	}
}
