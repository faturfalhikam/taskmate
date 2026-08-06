package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/bimasaktiproject/taskmate/internal/domain"
	"github.com/bimasaktiproject/taskmate/internal/integration/nineRouter"
	"github.com/bimasaktiproject/taskmate/internal/parser"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type messageService struct {
	messageRepo domain.MessageRepository
	taskSvc     domain.TaskService
	notifSvc    domain.NotificationService
	taskParser  *parser.TaskInputParser
	gateway     domain.WhatsAppGateway
	groupID     string
	aiClient    *nineRouter.Client
	log         *zap.Logger
}

// NewMessageService creates a new MessageService.
func NewMessageService(
	messageRepo domain.MessageRepository,
	taskSvc domain.TaskService,
	notifSvc domain.NotificationService,
	taskParser *parser.TaskInputParser,
	gateway domain.WhatsAppGateway,
	groupID string,
	aiClient *nineRouter.Client,
	log *zap.Logger,
) domain.MessageService {
	return &messageService{
		messageRepo: messageRepo,
		taskSvc:     taskSvc,
		notifSvc:    notifSvc,
		taskParser:  taskParser,
		gateway:     gateway,
		groupID:     groupID,
		aiClient:    aiClient,
		log:         log,
	}
}

// SaveMessage persists an incoming message.
func (s *messageService) SaveMessage(ctx context.Context, msg *domain.Message) (*domain.Message, error) {
	return s.messageRepo.Create(ctx, msg)
}

// ProcessIncoming saves the message and dispatches any command.
func (s *messageService) ProcessIncoming(ctx context.Context, msg *domain.Message) error {
	// Save to DB
	if _, err := s.messageRepo.Create(ctx, msg); err != nil {
		s.log.Error("failed to save message", zap.Error(err))
		if strings.Contains(err.Error(), "SQLSTATE 23505") || strings.Contains(err.Error(), "duplicate key value") {
			s.log.Info("message already processed, skipping duplicate")
			return nil
		}
		// Don't return for other errors — we still want to try to process the command
	}

	if msg.Text == nil || *msg.Text == "" {
		return nil
	}

	cmd := parser.ParseCommand(*msg.Text)
	if cmd == nil {
		s.log.Debug("non-command message, ignoring", zap.String("text", *msg.Text))
		return nil
	}

	s.log.Info("command received",
		zap.String("cmd", string(cmd.Type)),
		zap.Strings("args", cmd.Args),
	)

	reply, err := s.dispatch(ctx, cmd)
	if err != nil {
		s.log.Error("command dispatch failed", zap.Error(err), zap.String("cmd", string(cmd.Type)))
		reply = fmt.Sprintf("Error: %s", err.Error())
	}

	if reply != "" {
		if sendErr := s.gateway.SendMessage(ctx, s.groupID, reply); sendErr != nil {
			s.log.Error("failed to send reply", zap.Error(sendErr))
		}
	}

	return nil
}

// dispatch routes the command to the appropriate handler and returns a reply string.
func (s *messageService) dispatch(ctx context.Context, cmd *parser.ParsedCommand) (string, error) {
	switch cmd.Type {
	case parser.CmdTask:
		return s.handleTask(ctx, cmd)
	case parser.CmdList:
		return s.handleList(ctx)
	case parser.CmdToday:
		return s.handleToday(ctx)
	case parser.CmdWeek:
		return s.handleWeek(ctx)
	case parser.CmdOverdue:
		return s.handleOverdue(ctx)
	case parser.CmdDone:
		return s.handleDone(ctx, cmd)
	case parser.CmdDelete:
		return s.handleDelete(ctx, cmd)
	case parser.CmdSummary:
		return s.handleSummary(ctx)
	case parser.CmdSnooze:
		return s.handleSnooze(ctx, cmd)
	case parser.CmdReset:
		return s.handleReset(cmd)
	case parser.CmdAI:
		return s.handleAI(ctx, cmd)
	case parser.CmdHelp:
		return parser.FormatHelp(), nil
	case parser.CmdUnknown:
		return "Perintah tidak dikenal. Ketik /help untuk melihat daftar perintah.", nil
	default:
		return "Perintah tidak dikenal.", nil
	}
}

func (s *messageService) handleTask(ctx context.Context, cmd *parser.ParsedCommand) (string, error) {
	if len(cmd.Args) == 0 {
		return "Format: /task\n<judul>\n<tanggal jam>\npriority <level>", nil
	}

	input, err := s.taskParser.Parse(cmd.Args)
	if err != nil {
		return fmt.Sprintf("Format salah: %s", err.Error()), nil
	}

	task, err := s.taskSvc.CreateTask(ctx, *input)
	if err != nil {
		return "", fmt.Errorf("create task: %w", err)
	}

	return parser.FormatTaskCreated(task, s.taskParser.Loc()), nil
}

func (s *messageService) handleToday(ctx context.Context) (string, error) {
	tasks, err := s.taskSvc.GetTodayTasks(ctx)
	if err != nil {
		return "", err
	}
	return parser.FormatTaskList("TODAY", tasks, s.taskParser.Loc()), nil
}

func (s *messageService) handleWeek(ctx context.Context) (string, error) {
	tasks, err := s.taskSvc.GetWeekTasks(ctx)
	if err != nil {
		return "", err
	}
	return parser.FormatTaskList("THIS WEEK", tasks, s.taskParser.Loc()), nil
}

func (s *messageService) handleOverdue(ctx context.Context) (string, error) {
	tasks, err := s.taskSvc.GetOverdueTasks(ctx)
	if err != nil {
		return "", err
	}
	return parser.FormatTaskList("OVERDUE", tasks, s.taskParser.Loc()), nil
}

func (s *messageService) handleList(ctx context.Context) (string, error) {
	tasks, err := s.taskSvc.GetPendingTasks(ctx)
	if err != nil {
		return "", err
	}
	return parser.FormatPendingList(tasks, s.taskParser.Loc()), nil
}

func (s *messageService) handleDone(ctx context.Context, cmd *parser.ParsedCommand) (string, error) {
	if len(cmd.Args) == 0 {
		return "Format: /done <task-id>", nil
	}
	id, err := parseUUID(cmd.Args[0])
	if err != nil {
		return "ID task tidak valid. Gunakan UUID yang tertera saat task dibuat.", nil
	}

	task, err := s.taskSvc.CompleteTask(ctx, id)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Task selesai!\nTitle: %s", task.Title), nil
}

func (s *messageService) handleDelete(ctx context.Context, cmd *parser.ParsedCommand) (string, error) {
	if len(cmd.Args) == 0 {
		return "Format: /delete <task-id>", nil
	}
	id, err := parseUUID(cmd.Args[0])
	if err != nil {
		return "ID task tidak valid.", nil
	}

	if err := s.taskSvc.DeleteTask(ctx, id); err != nil {
		return "", err
	}
	return "Task telah dihapus.", nil
}

func (s *messageService) handleSummary(ctx context.Context) (string, error) {
	summary, err := s.taskSvc.GetSummary(ctx)
	if err != nil {
		return "", err
	}
	return parser.FormatSummary(summary, s.taskParser.Loc()), nil
}

func (s *messageService) handleSnooze(ctx context.Context, cmd *parser.ParsedCommand) (string, error) {
	// /snooze <id> <duration>  e.g. /snooze abc-uuid 2h
	if len(cmd.Args) < 2 {
		return "Format: /snooze <task-id> <durasi>  contoh: /snooze <id> 2h", nil
	}
	return "Fitur snooze akan segera hadir!", nil
}

// handleReset clears the AI conversation history for this chat.
func (s *messageService) handleReset(cmd *parser.ParsedCommand) (string, error) {
	if s.aiClient == nil || !s.aiClient.Enabled() {
		return "AI chat tidak aktif.", nil
	}
	s.aiClient.ResetHistory(s.groupID)
	return "Percakapan AI di-reset. Mulai topik baru!", nil
}

// handleAI forwards the /ai <pesan> to 9Router and returns the reply.
func (s *messageService) handleAI(ctx context.Context, cmd *parser.ParsedCommand) (string, error) {
	if s.aiClient == nil || !s.aiClient.Enabled() {
		return "AI chat tidak aktif. Pastikan 9Router berjalan di localhost:20128.", nil
	}
	if len(cmd.Args) == 0 {
		return "Format: /ai <pesan>\nContoh: /ai Apa itu blockchain?", nil
	}

	text := strings.Join(cmd.Args, " ")
	s.log.Info("ai command received", zap.String("text", text))

	reply, err := s.aiClient.Chat(ctx, s.groupID, text)
	if err != nil {
		s.log.Error("ai command: 9router error", zap.Error(err))
		return "AI tidak bisa diakses saat ini. Coba lagi nanti.", nil
	}
	return reply, nil
}

// handleAIChat sends a non-command message to 9Router and replies to the group.
// Runs in a goroutine so it does not block the webhook handler.
func (s *messageService) handleAIChat(ctx context.Context, chatID, text string) {
	s.log.Debug("ai chat: sending to 9router", zap.String("chat", chatID), zap.String("text", text))

	reply, err := s.aiClient.Chat(ctx, chatID, text)
	if err != nil {
		s.log.Error("ai chat: 9router error", zap.Error(err))
		// Optionally notify on persistent errors (skip to keep chat clean)
		return
	}

	if reply == "" {
		return
	}

	if sendErr := s.gateway.SendMessage(ctx, chatID, reply); sendErr != nil {
		s.log.Error("ai chat: failed to send reply", zap.Error(sendErr))
	}
}

// ─── helpers ──────────────────────────────────────────────────────────────────

func parseUUID(s string) (uuid.UUID, error) {
	s = strings.TrimSpace(s)
	return uuid.Parse(s)
}

// jsonMeta converts a map to JSON bytes for activity logging.
func jsonMeta(v interface{}) []byte {
	b, _ := json.Marshal(v)
	return b
}
