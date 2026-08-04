// Package ai provides AI-ready interfaces and stub implementations for
// TaskMate's intelligent features.
//
// Current state: stub implementations only.
// Future: wire in OpenAI / Ollama implementations without touching business layer.
package ai

import (
	"context"
	"fmt"
	"time"

	"github.com/bimasaktiproject/taskmate/internal/domain"
	"github.com/bimasaktiproject/taskmate/internal/parser"
)

// ─── TaskParser stub ──────────────────────────────────────────────────────────

// RuleBasedTaskParser is the current stub for domain.TaskParser.
// It delegates to the rule-based parser.
type RuleBasedTaskParser struct {
	inner *parser.TaskInputParser
}

// NewRuleBasedTaskParser creates a new stub task parser.
func NewRuleBasedTaskParser(loc *time.Location) domain.TaskParser {
	return &RuleBasedTaskParser{inner: parser.NewTaskInputParser(loc)}
}

// Parse implements domain.TaskParser by delegating to the rule-based parser.
func (p *RuleBasedTaskParser) Parse(_ context.Context, text string) (*domain.CreateTaskInput, error) {
	cmd := parser.ParseCommand(text)
	if cmd == nil {
		// Treat entire text as task title
		return &domain.CreateTaskInput{
			Title:    text,
			Priority: domain.TaskPriorityMedium,
			Source:   domain.TaskSourceAI,
		}, nil
	}
	return p.inner.Parse(cmd.Args)
}

// ─── ReminderAdvisor stub ─────────────────────────────────────────────────────

// DefaultReminderAdvisor is the current stub for domain.ReminderAdvisor.
type DefaultReminderAdvisor struct{}

// NewDefaultReminderAdvisor creates a new advisor stub.
func NewDefaultReminderAdvisor() domain.ReminderAdvisor {
	return &DefaultReminderAdvisor{}
}

// Suggest implements domain.ReminderAdvisor by returning 1 hour before due date.
func (a *DefaultReminderAdvisor) Suggest(_ context.Context, task *domain.Task) (*time.Time, error) {
	if task.DueAt == nil {
		return nil, fmt.Errorf("task has no due date")
	}
	t := task.DueAt.Add(-1 * time.Hour)
	return &t, nil
}

// ─── Future: OpenAI implementation ────────────────────────────────────────────
// To add OpenAI support:
//   1. Create internal/ai/openai/task_parser.go
//   2. Implement domain.TaskParser using the OpenAI API
//   3. Wire it in cmd/api/main.go via dependency injection
//   4. No changes needed in service or handler layers
