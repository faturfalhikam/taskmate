package config

import (
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config holds all application configuration loaded from environment variables.
type Config struct {
	App        AppConfig
	Database   DatabaseConfig
	WAHA       WAHAConfig
	Reminder   ReminderConfig
	NineRouter NineRouterConfig
}

type AppConfig struct {
	Name     string
	Env      string
	Port     string
	Timezone string
}

type DatabaseConfig struct {
	URL             string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

type WAHAConfig struct {
	BaseURL  string
	APIKey   string
	Session  string
	GroupID  string
	BotPhone string
}

type ReminderConfig struct {
	// Daily briefing time e.g. "08:30"
	MorningTime string
	// Afternoon reminder time e.g. "14:00"
	AfternoonTime string
	// End of day summary time e.g. "16:30"
	EveningTime string
	// Cron interval for reminder worker
	WorkerInterval time.Duration
}

// NineRouterConfig holds the 9Router AI gateway configuration.
type NineRouterConfig struct {
	// BaseURL e.g. "http://localhost:20128/v1"
	BaseURL string
	// APIKey is optional for local 9Router
	APIKey string
	// Model to use, e.g. "gpt-4o", "claude-opus-4-5", "gemini-2.0-flash"
	Model string
	// SystemPrompt is the AI's personality/instructions
	SystemPrompt string
	// MaxHistory is max messages kept per chat session
	MaxHistory int
}

// Load reads configuration from environment variables using Viper.
func Load() (*Config, error) {
	v := viper.New()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// Defaults
	v.SetDefault("APP_NAME", "TaskMate")
	v.SetDefault("APP_ENV", "development")
	v.SetDefault("APP_PORT", "8080")
	v.SetDefault("TIMEZONE", "Asia/Jakarta")

	v.SetDefault("DB_MAX_OPEN_CONNS", 25)
	v.SetDefault("DB_MAX_IDLE_CONNS", 5)
	v.SetDefault("DB_CONN_MAX_LIFETIME", "15m")

	v.SetDefault("WAHA_SESSION", "default")

	v.SetDefault("REMINDER_MORNING_TIME", "08:30")
	v.SetDefault("REMINDER_AFTERNOON_TIME", "14:00")
	v.SetDefault("REMINDER_EVENING_TIME", "16:30")
	v.SetDefault("REMINDER_WORKER_INTERVAL", "1m")

	v.SetDefault("NINE_ROUTER_URL", "http://localhost:20128/v1")
	v.SetDefault("NINE_ROUTER_MODEL", "gpt-4o")
	v.SetDefault("NINE_ROUTER_MAX_HISTORY", 40)
	v.SetDefault("NINE_ROUTER_SYSTEM_PROMPT", "Kamu adalah asisten AI yang membantu dan ramah. Jawab dalam bahasa yang sama dengan pertanyaan user. Jika user berbahasa Indonesia, balas dalam bahasa Indonesia. Berikan jawaban yang jelas dan informatif.")

	connLifetime, err := time.ParseDuration(v.GetString("DB_CONN_MAX_LIFETIME"))
	if err != nil {
		connLifetime = 15 * time.Minute
	}

	workerInterval, err := time.ParseDuration(v.GetString("REMINDER_WORKER_INTERVAL"))
	if err != nil {
		workerInterval = time.Minute
	}

	cfg := &Config{
		App: AppConfig{
			Name:     v.GetString("APP_NAME"),
			Env:      v.GetString("APP_ENV"),
			Port:     v.GetString("APP_PORT"),
			Timezone: v.GetString("TIMEZONE"),
		},
		Database: DatabaseConfig{
			URL:             v.GetString("DATABASE_URL"),
			MaxOpenConns:    v.GetInt("DB_MAX_OPEN_CONNS"),
			MaxIdleConns:    v.GetInt("DB_MAX_IDLE_CONNS"),
			ConnMaxLifetime: connLifetime,
		},
		WAHA: WAHAConfig{
			BaseURL:  v.GetString("WAHA_URL"),
			APIKey:   v.GetString("WAHA_API_KEY"),
			Session:  v.GetString("WAHA_SESSION"),
			GroupID:  v.GetString("GROUP_ID"),
			BotPhone: v.GetString("BOT_PHONE"),
		},
		Reminder: ReminderConfig{
			MorningTime:    v.GetString("REMINDER_MORNING_TIME"),
			AfternoonTime:  v.GetString("REMINDER_AFTERNOON_TIME"),
			EveningTime:    v.GetString("REMINDER_EVENING_TIME"),
			WorkerInterval: workerInterval,
		},
		NineRouter: NineRouterConfig{
			BaseURL:      v.GetString("NINE_ROUTER_URL"),
			APIKey:       v.GetString("NINE_ROUTER_API_KEY"),
			Model:        v.GetString("NINE_ROUTER_MODEL"),
			SystemPrompt: v.GetString("NINE_ROUTER_SYSTEM_PROMPT"),
			MaxHistory:   v.GetInt("NINE_ROUTER_MAX_HISTORY"),
		},
	}

	return cfg, nil
}
