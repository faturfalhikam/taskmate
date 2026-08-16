package parser

import (
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/bimasaktiproject/taskmate/internal/domain"
)

// CommandType represents the type of command parsed from a message.
type CommandType string

const (
	CmdTask      CommandType = "/task"
	CmdChecklist CommandType = "/checklist"
	CmdList      CommandType = "/list"
	CmdToday   CommandType = "/today"
	CmdWeek    CommandType = "/week"
	CmdOverdue CommandType = "/overdue"
	CmdDone    CommandType = "/done"
	CmdDelete  CommandType = "/delete"
	CmdSnooze  CommandType = "/snooze"
	CmdEdit    CommandType = "/edit"
	CmdSummary CommandType = "/summary"
	CmdReset   CommandType = "/reset"
	CmdAI      CommandType = "/ai"
	// Snippet commands
	CmdSave    CommandType = "/save"
	CmdCred    CommandType = "/cred"
	CmdNote    CommandType = "/note"
	CmdGet     CommandType = "/get"
	CmdHelp    CommandType = "/help"
	CmdUnknown CommandType = ""
)

// ParsedCommand holds the result of parsing a WhatsApp message.
type ParsedCommand struct {
	Type    CommandType
	Args    []string
	RawText string
}

// ParseCommand parses a raw text message into a ParsedCommand.
// Returns nil if the text is not a command.
func ParseCommand(text string) *ParsedCommand {
	text = strings.TrimSpace(text)
	if !strings.HasPrefix(text, "/") {
		return nil
	}

	lines := strings.Split(text, "\n")
	firstLine := strings.TrimSpace(lines[0])
	parts := strings.Fields(firstLine)
	if len(parts) == 0 {
		return nil
	}

	cmd := strings.ToLower(parts[0])
	args := make([]string, 0)

	// Remaining tokens on first line
	if len(parts) > 1 {
		args = append(args, parts[1:]...)
	}
	// Additional lines as arguments
	for _, line := range lines[1:] {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			args = append(args, trimmed)
		}
	}

	return &ParsedCommand{
		Type:    matchCommand(cmd),
		Args:    args,
		RawText: text,
	}
}

func matchCommand(cmd string) CommandType {
	switch cmd {
	case "/task":
		return CmdTask
	case "/checklist":
		return CmdChecklist
	case "/list":
		return CmdList
	case "/today":
		return CmdToday
	case "/week":
		return CmdWeek
	case "/overdue":
		return CmdOverdue
	case "/done":
		return CmdDone
	case "/delete":
		return CmdDelete
	case "/snooze":
		return CmdSnooze
	case "/edit":
		return CmdEdit
	case "/summary":
		return CmdSummary
	case "/reset":
		return CmdReset
	case "/ai":
		return CmdAI
	case "/save":
		return CmdSave
	case "/cred":
		return CmdCred
	case "/note":
		return CmdNote
	case "/get":
		return CmdGet
	case "/help":
		return CmdHelp
	default:
		return CmdUnknown
	}
}

// ─── Task Input Parser ────────────────────────────────────────────────────────

// TaskInputParser parses /task command arguments into a CreateTaskInput.
// This is the simple rule-based parser. AI parser will implement domain.TaskParser.
type TaskInputParser struct {
	loc *time.Location
}

func NewTaskInputParser(loc *time.Location) *TaskInputParser {
	return &TaskInputParser{loc: loc}
}

// Loc returns the timezone location configured for this parser.
func (p *TaskInputParser) Loc() *time.Location { return p.loc }

// Parse extracts task fields from the command arguments.
//
// Expected format:
//
//	/task
//	Title of the task
//	Tanggal jam HH:MM  (e.g. "Besok jam 14:00" or "2024-01-15 14:00")
//	priority high|medium|low|critical
func (p *TaskInputParser) Parse(args []string) (*domain.CreateTaskInput, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf("task title is required")
	}

	input := &domain.CreateTaskInput{
		Priority: domain.TaskPriorityMedium,
		Source:   domain.TaskSourceWhatsApp,
	}

	remaining := make([]string, 0, len(args))
	for _, arg := range args {
		lower := strings.ToLower(strings.TrimSpace(arg))

		// Priority detection
		if strings.HasPrefix(lower, "priority ") {
			p.parsePriority(strings.TrimPrefix(lower, "priority "), input)
			continue
		}
		if prio, ok := extractInlinePriority(lower); ok {
			input.Priority = prio
			continue
		}

		// Due date detection
		if due, ok := p.parseDue(arg); ok {
			input.DueAt = &due
			continue
		}

		remaining = append(remaining, arg)
	}

	if len(remaining) == 0 {
		return nil, fmt.Errorf("task title is required")
	}

	input.Title = strings.Join(remaining, " ")
	return input, nil
}

func (p *TaskInputParser) parsePriority(s string, input *domain.CreateTaskInput) {
	switch strings.TrimSpace(s) {
	case "low":
		input.Priority = domain.TaskPriorityLow
	case "medium", "normal":
		input.Priority = domain.TaskPriorityMedium
	case "high":
		input.Priority = domain.TaskPriorityHigh
	case "critical", "urgent":
		input.Priority = domain.TaskPriorityCritical
	}
}

func extractInlinePriority(s string) (domain.TaskPriority, bool) {
	s = strings.TrimSpace(strings.ToLower(s))
	switch s {
	case "low", "medium", "high", "critical", "urgent":
	default:
		return "", false
	}
	switch s {
	case "low":
		return domain.TaskPriorityLow, true
	case "medium":
		return domain.TaskPriorityMedium, true
	case "high":
		return domain.TaskPriorityHigh, true
	case "critical", "urgent":
		return domain.TaskPriorityCritical, true
	}
	return "", false
}

// parseDue tries to parse a due date from a string.
// Supports: "besok jam 14:00", "2024-01-15 14:00", "jam 14:00"
func (p *TaskInputParser) parseDue(s string) (time.Time, bool) {
	now := time.Now().In(p.loc)
	lower := strings.ToLower(strings.TrimSpace(s))

	// Absolute: "2006-01-02 15:04"
	if t, err := time.ParseInLocation("2006-01-02 15:04", s, p.loc); err == nil {
		return t, true
	}

	// Extract time part HH:MM
	var hhmm string
	for _, tok := range strings.Fields(lower) {
		if isHHMM(tok) {
			hhmm = tok
		}
	}

	var baseDate time.Time
	if strings.Contains(lower, "besok") || strings.Contains(lower, "tomorrow") {
		baseDate = now.Add(24 * time.Hour)
	} else if strings.Contains(lower, "lusa") {
		baseDate = now.Add(48 * time.Hour)
	} else if strings.Contains(lower, "jam") || strings.Contains(lower, "pukul") {
		baseDate = now
	} else {
		return time.Time{}, false
	}

	if hhmm == "" {
		// Default to end of working day
		hhmm = "17:00"
	}

	var h, m int
	fmt.Sscanf(hhmm, "%d:%d", &h, &m)
	result := time.Date(baseDate.Year(), baseDate.Month(), baseDate.Day(), h, m, 0, 0, p.loc)
	return result, true
}

func isHHMM(s string) bool {
	if len(s) < 4 || len(s) > 5 {
		return false
	}
	for i, r := range s {
		if i == 2 {
			if r != ':' {
				return false
			}
		} else if !unicode.IsDigit(r) {
			return false
		}
	}
	return strings.Contains(s, ":")
}

// ParseChecklistInput parses /checklist arguments.
// Format: <hari> <jam> <menit sebelum> <judul>
// e.g., "monday 17:00 10 Mengisi report"
func ParseChecklistInput(args []string, loc *time.Location) (*domain.CreateChecklistInput, error) {
	// First line might contain all the fields if it's inline, or multi-line
	// We'll flatten args into words first
	var words []string
	for _, arg := range args {
		words = append(words, strings.Fields(arg)...)
	}

	if len(words) < 4 {
		return nil, fmt.Errorf("argumen kurang lengkap")
	}

	dayOfWeek := strings.ToLower(words[0])
	switch dayOfWeek {
	case "monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday", "everyday", "daily":
		if dayOfWeek == "daily" {
			dayOfWeek = "everyday"
		}
	default:
		return nil, fmt.Errorf("hari harus dalam bahasa inggris (monday, tuesday, dll) atau everyday")
	}

	timeStr := words[1]
	if !isHHMM(timeStr) {
		return nil, fmt.Errorf("format jam salah, harus HH:MM (contoh: 17:00)")
	}

	var h, m int
	fmt.Sscanf(timeStr, "%d:%d", &h, &m)
	// We use an arbitrary date for time only storage
	execTime := time.Date(1, 1, 1, h, m, 0, 0, loc)

	var offset int
	if _, err := fmt.Sscanf(words[2], "%d", &offset); err != nil {
		return nil, fmt.Errorf("waktu pengingat harus berupa angka (kelipatan menit)")
	}

	if offset%5 != 0 {
		return nil, fmt.Errorf("waktu pengingat harus dalam kelipatan 5 menit (contoh: 5, 10, 15)")
	}

	title := strings.Join(words[3:], " ")
	if title == "" {
		return nil, fmt.Errorf("judul checklist tidak boleh kosong")
	}

	return &domain.CreateChecklistInput{
		Title:          title,
		DayOfWeek:      dayOfWeek,
		ExecuteTime:    execTime,
		ReminderOffset: int32(offset),
	}, nil
}
