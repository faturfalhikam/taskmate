package parser_test

import (
	"testing"
	"time"

	"github.com/bimasaktiproject/taskmate/internal/domain"
	"github.com/bimasaktiproject/taskmate/internal/parser"
)

var jakartaLoc = func() *time.Location {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	return loc
}()

// ─── ParseCommand tests ───────────────────────────────────────────────────────

func TestParseCommand_Task(t *testing.T) {
	cmd := parser.ParseCommand("/task\nDeploy checkout\nBesok jam 14:00\npriority high")
	if cmd == nil {
		t.Fatal("expected non-nil command")
	}
	if cmd.Type != parser.CmdTask {
		t.Errorf("expected /task, got %s", cmd.Type)
	}
	if len(cmd.Args) == 0 {
		t.Error("expected args")
	}
}

func TestParseCommand_Today(t *testing.T) {
	cmd := parser.ParseCommand("/today")
	if cmd == nil || cmd.Type != parser.CmdToday {
		t.Errorf("expected /today command")
	}
}

func TestParseCommand_Done(t *testing.T) {
	cmd := parser.ParseCommand("/done abc-123")
	if cmd == nil || cmd.Type != parser.CmdDone {
		t.Errorf("expected /done command")
	}
	if len(cmd.Args) == 0 || cmd.Args[0] != "abc-123" {
		t.Errorf("expected arg abc-123, got %v", cmd.Args)
	}
}

func TestParseCommand_Unknown(t *testing.T) {
	cmd := parser.ParseCommand("/unknown")
	if cmd == nil {
		t.Fatal("expected non-nil command for unknown")
	}
	if cmd.Type != parser.CmdUnknown {
		t.Errorf("expected unknown command type, got %s", cmd.Type)
	}
}

func TestParseCommand_NonCommand(t *testing.T) {
	cmd := parser.ParseCommand("Hello, how are you?")
	if cmd != nil {
		t.Error("expected nil for non-command message")
	}
}

func TestParseCommand_Empty(t *testing.T) {
	cmd := parser.ParseCommand("")
	if cmd != nil {
		t.Error("expected nil for empty message")
	}
}

// ─── TaskInputParser tests ────────────────────────────────────────────────────

func TestTaskInputParser_BasicTitle(t *testing.T) {
	p := parser.NewTaskInputParser(jakartaLoc)
	input, err := p.Parse([]string{"Deploy checkout production"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if input.Title != "Deploy checkout production" {
		t.Errorf("expected title 'Deploy checkout production', got %q", input.Title)
	}
	if input.Priority != domain.TaskPriorityMedium {
		t.Errorf("expected default MEDIUM priority, got %s", input.Priority)
	}
}

func TestTaskInputParser_WithPriority(t *testing.T) {
	p := parser.NewTaskInputParser(jakartaLoc)
	input, err := p.Parse([]string{"Fix bug", "priority high"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if input.Priority != domain.TaskPriorityHigh {
		t.Errorf("expected HIGH priority, got %s", input.Priority)
	}
}

func TestTaskInputParser_WithDueDateBesok(t *testing.T) {
	p := parser.NewTaskInputParser(jakartaLoc)
	input, err := p.Parse([]string{"Meeting client", "Besok jam 10:00"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if input.DueAt == nil {
		t.Error("expected due date to be parsed")
	}
	if input.DueAt.Hour() != 10 || input.DueAt.Minute() != 0 {
		t.Errorf("expected due at 10:00, got %s", input.DueAt.Format("15:04"))
	}
}

func TestTaskInputParser_EmptyArgs(t *testing.T) {
	p := parser.NewTaskInputParser(jakartaLoc)
	_, err := p.Parse([]string{})
	if err == nil {
		t.Error("expected error for empty args")
	}
}

func TestTaskInputParser_PriorityOnly(t *testing.T) {
	p := parser.NewTaskInputParser(jakartaLoc)
	_, err := p.Parse([]string{"priority high"})
	// Priority only → no title → error
	if err == nil {
		t.Error("expected error when only priority is provided")
	}
}

// ─── Formatter tests ──────────────────────────────────────────────────────────

func TestFormatHelp(t *testing.T) {
	help := parser.FormatHelp()
	if len(help) == 0 {
		t.Error("expected non-empty help text")
	}
	for _, cmd := range []string{"/task", "/today", "/done", "/summary"} {
		if !contains(help, cmd) {
			t.Errorf("expected help to contain %q", cmd)
		}
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(s) > 0 && containsStr(s, sub))
}

func containsStr(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
