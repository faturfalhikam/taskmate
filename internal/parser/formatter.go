package parser

import (
	"fmt"
	"strings"
	"time"

	"github.com/bimasaktiproject/taskmate/internal/domain"
	"github.com/bimasaktiproject/taskmate/pkg/timeutil"
)

const divider = "━━━━━━━━━━━━━━"

// FormatTaskList formats a list of tasks for WhatsApp display.
func FormatTaskList(title string, tasks []*domain.Task, loc *time.Location) string {
	var sb strings.Builder
	sb.WriteString(divider + "\n")
	sb.WriteString(fmt.Sprintf("[%s]\n", title))
	sb.WriteString(divider + "\n")

	if len(tasks) == 0 {
		sb.WriteString("Tidak ada task.\n")
		sb.WriteString(divider)
		return sb.String()
	}

	for i, t := range tasks {
		sb.WriteString(fmt.Sprintf("\n%d. %s\n", i+1, t.Title))
		if t.DueAt != nil {
			sb.WriteString(fmt.Sprintf("   Due: %s\n", timeutil.FormatDueAt(t.DueAt, loc)))
		}
		sb.WriteString(fmt.Sprintf("   Status: %s | Priority: %s\n", t.Status, t.Priority))
	}

	sb.WriteString(divider)
	return sb.String()
}

// FormatPendingList formats pending tasks with their IDs for /done and /delete usage.
func FormatPendingList(tasks []*domain.Task, loc *time.Location) string {
	var sb strings.Builder
	sb.WriteString(divider + "\n")
	sb.WriteString("[PENDING TASKS]\n")
	sb.WriteString(divider + "\n")

	if len(tasks) == 0 {
		sb.WriteString("\nSemua task sudah selesai!\n")
		sb.WriteString(divider)
		return sb.String()
	}

	for i, t := range tasks {
		sb.WriteString(fmt.Sprintf("\n%d. %s\n", i+1, t.Title))
		if t.DueAt != nil {
			sb.WriteString(fmt.Sprintf("   Due: %s\n", timeutil.FormatDueAt(t.DueAt, loc)))
		}
		sb.WriteString(fmt.Sprintf("   Status: %s | Priority: %s\n", t.Status, t.Priority))
		sb.WriteString(fmt.Sprintf("   ID: %s\n", t.ID))
	}

	sb.WriteString(divider + "\n")
	sb.WriteString("Gunakan ID di atas untuk /done atau /delete\n")
	sb.WriteString(divider)
	return sb.String()
}

// FormatAllDataList formats all tasks and snippets for /list usage.
func FormatAllDataList(tasks []*domain.Task, snippets []*domain.Snippet, loc *time.Location) string {
	var sb strings.Builder
	sb.WriteString(divider + "\n")
	sb.WriteString("[ALL DATA]\n")
	sb.WriteString(divider + "\n")

	if len(tasks) == 0 && len(snippets) == 0 {
		sb.WriteString("\nTidak ada data sama sekali!\n")
		sb.WriteString(divider)
		return sb.String()
	}

	if len(tasks) > 0 {
		sb.WriteString("\n[TASKS]\n")
		for i, t := range tasks {
			sb.WriteString(fmt.Sprintf("\n%d. %s\n", i+1, t.Title))
			if t.DueAt != nil {
				sb.WriteString(fmt.Sprintf("   Due: %s\n", timeutil.FormatDueAt(t.DueAt, loc)))
			}
			sb.WriteString(fmt.Sprintf("   Status: %s | Priority: %s\n", t.Status, t.Priority))
			sb.WriteString(fmt.Sprintf("   ID: %s\n", t.ID))
		}
	}

	if len(snippets) > 0 {
		sb.WriteString("\n[SNIPPETS]\n")
		for i, s := range snippets {
			sb.WriteString(fmt.Sprintf("\n%d. %s\n", i+1, s.Title))
			sb.WriteString(fmt.Sprintf("   Category: %s\n", s.Category))
			sb.WriteString(fmt.Sprintf("   ID: %s\n", s.ID))
		}
	}

	sb.WriteString(divider + "\n")
	sb.WriteString("Gunakan /get <ID> untuk snippet\nGunakan /done atau /delete <ID> untuk task\n")
	sb.WriteString(divider)
	return sb.String()
}

// FormatSummary formats the daily summary message.
func FormatSummary(summary *domain.TaskSummary, loc *time.Location) string {
	var sb strings.Builder

	sb.WriteString(divider + "\n")
	sb.WriteString("SUMMARY\n")
	sb.WriteString(divider + "\n\n")

	sb.WriteString(fmt.Sprintf("Task Aktif  : %d\n", summary.Active))
	sb.WriteString(fmt.Sprintf("Overdue     : %d\n", summary.Overdue))
	sb.WriteString(fmt.Sprintf("Done Minggu : %d\n", summary.DoneWeek))
	sb.WriteString("\n")

	if len(summary.Today) > 0 {
		sb.WriteString(divider + "\n")
		sb.WriteString("[TODAY]\n")
		sb.WriteString(divider + "\n")
		for i, t := range summary.Today {
			sb.WriteString(fmt.Sprintf("\n%d. %s\n", i+1, t.Title))
			if t.DueAt != nil {
				sb.WriteString(fmt.Sprintf("   Due: %s\n", t.DueAt.In(loc).Format("15:04")))
			}
			sb.WriteString(fmt.Sprintf("   Priority: %s\n", t.Priority))
		}
		sb.WriteString(divider)
	}

	return sb.String()
}

// FormatDailyBriefing formats the morning briefing message.
func FormatDailyBriefing(todayTasks, overdueTasks []*domain.Task, loc *time.Location) string {
	var sb strings.Builder

	sb.WriteString(divider + "\n")
	sb.WriteString("DAILY BRIEFING\n")
	sb.WriteString(divider + "\n\n")

	sb.WriteString(fmt.Sprintf("Overdue : %d\n", len(overdueTasks)))
	sb.WriteString(fmt.Sprintf("Today   : %d\n", len(todayTasks)))

	if len(overdueTasks) > 0 {
		sb.WriteString("\n" + divider + "\n")
		sb.WriteString("[OVERDUE]\n")
		sb.WriteString(divider + "\n")
		for i, t := range overdueTasks {
			sb.WriteString(fmt.Sprintf("\n%d. %s\n", i+1, t.Title))
			if t.DueAt != nil {
				sb.WriteString(fmt.Sprintf("   Due: %s\n", timeutil.FormatDueAt(t.DueAt, loc)))
			}
		}
	}

	if len(todayTasks) > 0 {
		sb.WriteString("\n" + divider + "\n")
		sb.WriteString("[TODAY]\n")
		sb.WriteString(divider + "\n")
		for i, t := range todayTasks {
			sb.WriteString(fmt.Sprintf("\n%d. %s\n", i+1, t.Title))
			if t.DueAt != nil {
				sb.WriteString(fmt.Sprintf("   Due: %s\n", t.DueAt.In(loc).Format("15:04")))
			}
			sb.WriteString(fmt.Sprintf("   Priority: %s\n", t.Priority))
		}
	}

	sb.WriteString(divider)
	return sb.String()
}

// FormatTaskCreated formats the task creation confirmation message.
func FormatTaskCreated(t *domain.Task, loc *time.Location) string {
	var sb strings.Builder
	sb.WriteString(divider + "\n")
	sb.WriteString("TASK DIBUAT\n")
	sb.WriteString(divider + "\n\n")
	sb.WriteString(fmt.Sprintf("Title   : %s\n", t.Title))
	if t.Description != nil {
		sb.WriteString(fmt.Sprintf("Desc    : %s\n", *t.Description))
	}
	sb.WriteString(fmt.Sprintf("Priority: %s\n", t.Priority))
	if t.DueAt != nil {
		sb.WriteString(fmt.Sprintf("Due     : %s\n", timeutil.FormatDueAt(t.DueAt, loc)))
	}
	sb.WriteString(fmt.Sprintf("ID      : %s\n", t.ID))
	sb.WriteString(divider)
	return sb.String()
}

// FormatChecklistCreated formats the checklist creation confirmation message.
func FormatChecklistCreated(c *domain.Checklist) string {
	var sb strings.Builder
	sb.WriteString(divider + "\n")
	sb.WriteString("CHECKLIST DIBUAT\n")
	sb.WriteString(divider + "\n\n")
	sb.WriteString(fmt.Sprintf("Title       : %s\n", c.Title))
	sb.WriteString(fmt.Sprintf("Hari        : %s\n", c.DayOfWeek))
	sb.WriteString(fmt.Sprintf("Jam Eksekusi: %s\n", c.ExecuteTime.Format("15:04")))
	sb.WriteString(fmt.Sprintf("Pengingat   : %d menit sebelum\n", c.ReminderOffset))
	sb.WriteString(fmt.Sprintf("ID          : %s\n", c.ID))
	sb.WriteString(divider)
	return sb.String()
}

// FormatHelp formats the help message.
func FormatHelp() string {
	return divider + `
TASKMATE COMMANDS
` + divider + `

/task
  Buat task baru.
  Contoh:
  /task
  Deploy checkout production
  Besok jam 14:00
  priority high

/checklist <hari> <jam> <menit sebelum> <judul>
  Buat checklist/tugas rutin.
  hari: monday, tuesday, wednesday, thursday, friday, saturday, sunday, atau everyday
  jam: HH:MM
  menit sebelum: kelipatan 5 (contoh 5, 10, 15)
  Contoh: /checklist everyday 17:00 10 Mengisi report harian

/list    - Daftar semua data (Task & Snippet + ID)
/today   - Task hari ini
/week    - Task minggu ini
/overdue - Task yang telat
/done <ID> - Selesaikan task
/delete <ID> - Hapus task
/snooze <ID> <jam> - Tunda reminder
/summary - Ringkasan task

[SNIPPETS (Catatan/Kredensial)]
/save cred <Judul>
<Isi credential>

/save note <Judul>
<Isi catatan>

/cred <kata_kunci> - Cari credential
/note <kata_kunci> - Cari catatan
/get <ID>          - Tampilkan isi lengkap

[AI]
/ai <pesan> - Chat dengan AI
/reset   - Reset percakapan AI
/help    - Tampilkan bantuan

` + divider
}

// FormatSnippetList formats a list of snippets from search results.
func FormatSnippetList(title string, snippets []*domain.Snippet) string {
	var sb strings.Builder
	sb.WriteString(divider + "\n")
	sb.WriteString(fmt.Sprintf("[%s]\n", title))
	sb.WriteString(divider + "\n")

	if len(snippets) == 0 {
		sb.WriteString("Tidak ada hasil.\n")
		sb.WriteString(divider)
		return sb.String()
	}

	for i, s := range snippets {
		sb.WriteString(fmt.Sprintf("\n%d. %s\n", i+1, s.Title))
		sb.WriteString(fmt.Sprintf("   ID: %s\n", s.ID))
	}

	sb.WriteString(divider + "\n")
	sb.WriteString("Gunakan /get <ID> untuk melihat isi lengkap\n")
	sb.WriteString(divider)
	return sb.String()
}

// FormatSnippetDetail formats the full content of a snippet.
func FormatSnippetDetail(s *domain.Snippet) string {
	var sb strings.Builder
	sb.WriteString(divider + "\n")
	sb.WriteString(fmt.Sprintf("[%s] %s\n", strings.ToUpper(string(s.Category)), s.Title))
	sb.WriteString(divider + "\n\n")
	sb.WriteString(s.Content + "\n\n")
	sb.WriteString(divider)
	return sb.String()
}



// FormatReminderMessage formats the reminder push message.
func FormatReminderMessage(t *domain.Task, loc *time.Location) string {
	var sb strings.Builder
	sb.WriteString(divider + "\n")
	sb.WriteString("REMINDER\n")
	sb.WriteString(divider + "\n\n")
	sb.WriteString(fmt.Sprintf("%s\n", t.Title))
	if t.DueAt != nil {
		sb.WriteString(fmt.Sprintf("Due: %s\n", timeutil.FormatDueAt(t.DueAt, loc)))
		if timeutil.IsOverdue(t.DueAt) {
			sb.WriteString("Status: OVERDUE\n")
		}
	}
	sb.WriteString(fmt.Sprintf("Priority: %s\n", t.Priority))
	sb.WriteString(divider)
	return sb.String()
}

// FormatEndOfDay formats the end-of-day summary.
func FormatEndOfDay(pending, overdue []*domain.Task, doneCount int64, loc *time.Location) string {
	var sb strings.Builder
	sb.WriteString(divider + "\n")
	sb.WriteString("END OF DAY\n")
	sb.WriteString(divider + "\n\n")

	sb.WriteString(fmt.Sprintf("Done hari ini : %d\n", doneCount))
	sb.WriteString(fmt.Sprintf("Pending       : %d\n", len(pending)))
	sb.WriteString(fmt.Sprintf("Overdue       : %d\n", len(overdue)))

	if len(overdue) > 0 {
		sb.WriteString("\n" + divider + "\n")
		sb.WriteString("[PERLU PERHATIAN]\n")
		sb.WriteString(divider + "\n")
		for i, t := range overdue {
			sb.WriteString(fmt.Sprintf("\n%d. %s\n", i+1, t.Title))
			if t.DueAt != nil {
				sb.WriteString(fmt.Sprintf("   Due: %s\n", timeutil.FormatDueAt(t.DueAt, loc)))
			}
		}
	}

	sb.WriteString("\n" + divider + "\n")
	sb.WriteString("Selamat beristirahat!\n")
	sb.WriteString(divider)
	return sb.String()
}
