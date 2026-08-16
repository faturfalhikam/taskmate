package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bimasaktiproject/taskmate/database/sqlc"
	"github.com/bimasaktiproject/taskmate/internal/config"
	"github.com/bimasaktiproject/taskmate/internal/handler"
	"github.com/bimasaktiproject/taskmate/internal/integration/nineRouter"
	"github.com/bimasaktiproject/taskmate/internal/integration/waha"
	"github.com/bimasaktiproject/taskmate/internal/parser"
	"github.com/bimasaktiproject/taskmate/internal/repository"
	"github.com/bimasaktiproject/taskmate/internal/scheduler"
	"github.com/bimasaktiproject/taskmate/internal/service"
	"github.com/bimasaktiproject/taskmate/internal/worker"
	"github.com/bimasaktiproject/taskmate/pkg/logger"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

func main() {
	// ── Config ─────────────────────────────────────────────────────────────────
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load config: %v\n", err)
		os.Exit(1)
	}

	// ── Logger ─────────────────────────────────────────────────────────────────
	log := logger.Must(cfg.App.Env)
	defer log.Sync() //nolint:errcheck

	log.Info("TaskMate starting", zap.String("env", cfg.App.Env), zap.String("port", cfg.App.Port))

	// ── Timezone ───────────────────────────────────────────────────────────────
	loc, err := time.LoadLocation(cfg.App.Timezone)
	if err != nil {
		log.Fatal("invalid timezone", zap.String("timezone", cfg.App.Timezone), zap.Error(err))
	}

	// ── Database ───────────────────────────────────────────────────────────────
	dbCtx, dbCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer dbCancel()

	poolCfg, err := pgxpool.ParseConfig(cfg.Database.URL)
	if err != nil {
		log.Fatal("invalid database URL", zap.Error(err))
	}
	poolCfg.MaxConns = int32(cfg.Database.MaxOpenConns)
	poolCfg.MinConns = int32(cfg.Database.MaxIdleConns)
	poolCfg.MaxConnLifetime = cfg.Database.ConnMaxLifetime

	db, err := pgxpool.NewWithConfig(dbCtx, poolCfg)
	if err != nil {
		log.Fatal("failed to connect to database", zap.Error(err))
	}
	defer db.Close()

	if err := db.Ping(dbCtx); err != nil {
		log.Fatal("database ping failed", zap.Error(err))
	}
	log.Info("database connected")

	// ── Repositories ───────────────────────────────────────────────────────────
	taskRepo := repository.NewTaskRepository(db, log)
	messageRepo := repository.NewMessageRepository(db, log)
	reminderRepo := repository.NewReminderRepository(db, log)
	activityLogRepo := repository.NewActivityLogRepository(db, log)
	snippetRepo := repository.NewSnippetRepository(db, log)

	q := sqlcdb.New(db)
	checklistRepo := repository.NewChecklistRepository(q)

	// ── WAHA Gateway ───────────────────────────────────────────────────────────
	wahaClient := waha.New(cfg.WAHA, log)

	// ── 9Router AI Client ──────────────────────────────────────────────────────
	aiClient := nineRouter.New(nineRouter.Config{
		BaseURL:      cfg.NineRouter.BaseURL,
		APIKey:       cfg.NineRouter.APIKey,
		Model:        cfg.NineRouter.Model,
		SystemPrompt: cfg.NineRouter.SystemPrompt,
		MaxHistory:   cfg.NineRouter.MaxHistory,
	}, log)
	if aiClient.Enabled() {
		log.Info("9Router AI chat enabled",
			zap.String("url", cfg.NineRouter.BaseURL),
			zap.String("model", cfg.NineRouter.Model),
		)
	} else {
		log.Info("9Router AI chat disabled (NINE_ROUTER_URL not set)")
	}

	// ── Services ───────────────────────────────────────────────────────────────
	reminderSvc := service.NewReminderService(reminderRepo, loc, log)

	taskSvc := service.NewTaskService(taskRepo, reminderSvc, activityLogRepo, loc, log)

	notifSvc := service.NewNotificationService(taskSvc, wahaClient, cfg.WAHA.GroupID, loc, log)
	
	snippetSvc := service.NewSnippetService(snippetRepo, log)
	checklistSvc := service.NewChecklistService(checklistRepo, log)

	taskParser := parser.NewTaskInputParser(loc)

	messageSvc := service.NewMessageService(
		messageRepo, taskSvc, notifSvc, snippetSvc, checklistSvc,
		taskParser, wahaClient, cfg.WAHA.GroupID, aiClient, log,
	)

	// ── Handlers ───────────────────────────────────────────────────────────────
	webhookH := handler.NewWebhookHandler(messageSvc, cfg.WAHA.BotPhone, log)
	taskH := handler.NewTaskHandler(taskSvc, log)

	// ── Router ─────────────────────────────────────────────────────────────────
	if cfg.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(requestLogger(log))
	r.Use(gin.Recovery())

	r.GET("/health", handler.Health)

	// Webhook
	r.POST("/webhook/waha", webhookH.Handle)

	// Task REST API
	tasks := r.Group("/tasks")
	{
		tasks.GET("", taskH.List)
		tasks.POST("", taskH.Create)
		tasks.GET("/:id", taskH.Get)
		tasks.PATCH("/:id", taskH.Update)
		tasks.DELETE("/:id", taskH.Delete)
	}

	r.GET("/summary", taskH.Summary)

	// ── Background Workers ─────────────────────────────────────────────────────
	reminderWorker := worker.New(
		reminderSvc, taskRepo, checklistRepo, wahaClient,
		cfg.WAHA.GroupID, loc, cfg.Reminder.WorkerInterval, log,
	)

	dailyScheduler := scheduler.New(notifSvc, cfg.Reminder, loc, log)

	go reminderWorker.Start()
	go dailyScheduler.Start()

	// ── HTTP Server ────────────────────────────────────────────────────────────
	srv := &http.Server{
		Addr:         ":" + cfg.App.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Info("HTTP server listening", zap.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("HTTP server error", zap.Error(err))
		}
	}()

	// ── Graceful Shutdown ──────────────────────────────────────────────────────
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down gracefully...")

	reminderWorker.Stop()
	dailyScheduler.Stop()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("HTTP server shutdown error", zap.Error(err))
	}

	log.Info("TaskMate stopped")
}

// requestLogger is a Gin middleware that logs every request with Zap.
func requestLogger(log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path

		c.Next()

		fields := []zap.Field{
			zap.String("method", c.Request.Method),
			zap.String("path", path),
			zap.Int("status", c.Writer.Status()),
			zap.Duration("latency", time.Since(start)),
			zap.String("ip", c.ClientIP()),
		}

		if len(c.Errors) > 0 {
			fields = append(fields, zap.String("error", c.Errors.String()))
		}

		if c.Writer.Status() >= 500 {
			log.Error("request failed", fields...)
		} else if c.Writer.Status() >= 400 {
			log.Warn("request client error", fields...)
		} else {
			log.Info("request", fields...)
		}
	}
}
