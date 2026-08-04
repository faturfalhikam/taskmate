# TaskMate 🤖

> Personal task assistant berbasis WhatsApp — tanpa UI, tanpa notifikasi yang terlewat.

TaskMate adalah backend Go yang terintegrasi dengan WAHA (WhatsApp HTTP API) untuk menjadi personal assistant melalui WhatsApp Group. Bot membaca pesan, membuat task, mengirim reminder, dan merangkum progress harian — semuanya langsung di WhatsApp.

---

## Motivasi

> Saya sering lupa membuka Trello sehingga ada task yang pending hanya karena lupa. Saya tidak ingin membuat UI — semua interaksi dilakukan melalui WhatsApp Group.

---

## Fitur MVP

- ✅ Menerima webhook dari WAHA
- ✅ Membaca pesan masuk (text only, ignore media/status/delivery)
- ✅ Menyimpan semua chat ke database
- ✅ Membuat task via command `/task`
- ✅ Mengubah status task (`/done`, `/delete`)
- ✅ Reminder otomatis (worker interval 1 menit)
- ✅ Summary harian (`/summary`)
- ✅ Daily briefing 08:30, afternoon reminder 14:00, end-of-day 16:30
- ✅ REST API lengkap

---

## Tech Stack

| Layer | Technology |
|-------|-----------|
| Language | Go 1.26+ |
| HTTP Framework | Gin |
| Database | PostgreSQL 16 |
| DB Driver | pgx/v5 |
| Query Gen | sqlc |
| Migrations | golang-migrate |
| Containerization | Docker Compose |
| Logger | Zap |
| Config | Viper (ENV) |
| ID | UUID |
| Background Jobs | Internal cron worker + scheduler |
| WhatsApp API | WAHA |

---

## Arsitektur

```
cmd/api/          → Entry point, DI wiring, HTTP server
internal/
  config/         → Viper-based config loader
  domain/         → Entities, interfaces (repository, service, gateway, AI)
  repository/     → PostgreSQL implementations
  service/        → Business logic (TaskService, ReminderService, MessageService, NotificationService)
  handler/        → Gin HTTP handlers
  worker/         → ReminderWorker (runs every 1 minute)
  scheduler/      → DailyScheduler (morning, afternoon, evening)
  integration/
    waha/         → WAHA HTTP client + payload types
  parser/         → Command parser + message formatter
  ai/             → AI-ready stubs (TaskParser, ReminderAdvisor)
pkg/
  logger/         → Zap factory
  errors/         → Custom AppError with HTTP codes
  response/       → Standard API response envelope
  timeutil/       → Timezone-aware helpers
database/
  migration/      → golang-migrate SQL files
  query/          → sqlc SQL queries
```

---

## Cara Menjalankan

### Prerequisites

- Go 1.26+
- Docker & Docker Compose
- [golang-migrate CLI](https://github.com/golang-migrate/migrate#cli-usage)
- [WAHA instance](https://waha.devlike.pro/) yang sudah running

### 1. Clone & Setup

```bash
git clone <repo>
cd task-reminder

cp .env.example .env
# Edit .env sesuai environment Anda
```

### 2. Start PostgreSQL

```bash
# Via Docker Compose (recommended)
docker compose up -d postgres

# Atau gunakan PostgreSQL lokal — set DATABASE_URL di .env
```

### 3. Jalankan Migrasi

```bash
make migrate-up
```

### 4. Jalankan Aplikasi

```bash
# Development
make run

# Atau build binary dulu
make build
./bin/taskmate
```

### 5. Jalankan dengan Docker Compose (semua service)

```bash
docker compose up -d --build
```

---

## Konfigurasi

Semua konfigurasi melalui environment variable (lihat `.env.example`):

| Variable | Default | Keterangan |
|----------|---------|-----------|
| `DATABASE_URL` | — | PostgreSQL connection string |
| `APP_PORT` | `8080` | HTTP server port |
| `APP_ENV` | `development` | Environment (`development` / `production`) |
| `TIMEZONE` | `Asia/Jakarta` | Timezone untuk scheduling |
| `WAHA_URL` | — | URL WAHA API (e.g. `http://localhost:3000`) |
| `WAHA_API_KEY` | — | API key WAHA (opsional jika WAHA tanpa auth) |
| `WAHA_SESSION` | `default` | Nama session WAHA |
| `GROUP_ID` | — | WhatsApp Group JID (e.g. `6281XXXXXXXX@g.us`) |
| `BOT_PHONE` | — | Nomor bot untuk filter self-message |
| `REMINDER_MORNING_TIME` | `08:30` | Waktu Daily Briefing |
| `REMINDER_AFTERNOON_TIME` | `14:00` | Waktu Afternoon Reminder |
| `REMINDER_EVENING_TIME` | `16:30` | Waktu End of Day Summary |
| `REMINDER_WORKER_INTERVAL` | `1m` | Interval reminder worker |

### Cara Mendapatkan GROUP_ID

1. Buka WAHA dashboard
2. Kirim pesan ke grup
3. Lihat webhook event — `chatId` adalah Group JID yang diperlukan

---

## Migrasi Database

```bash
# Apply semua migration
make migrate-up

# Rollback 1 migration terakhir
make migrate-down

# Cek versi migration saat ini
make migrate-status

# Drop semua (BERBAHAYA)
make migrate-drop
```

---

## Testing

```bash
# Jalankan semua unit test
make test

# Dengan coverage report
make test-cover
```

Test tersedia untuk:
- `TaskService` — create, complete, delete, not-found, summary
- `CommandParser` — semua command type, edge cases
- `TaskInputParser` — title, priority, date parsing, Indonesian syntax
- `ReminderWorker` — start/stop, 30-min notification trigger

---

## Cara Menerima Webhook WAHA

### 1. Setup Webhook di WAHA

Di WAHA dashboard atau via API:

```bash
curl -X POST http://localhost:3000/api/sessions/default/webhooks \
  -H "Content-Type: application/json" \
  -d '{
    "url": "http://YOUR_SERVER:8080/webhook/waha",
    "events": ["message"]
  }'
```

### 2. Pesan Masuk

WAHA akan mengirim `POST /webhook/waha` untuk setiap pesan. TaskMate akan:
- Mengabaikan pesan dari bot sendiri
- Mengabaikan media (image, video, audio, sticker)
- Mengabaikan status update, delivery receipt, typing
- Hanya memproses **text message**

### 3. Ngrok untuk Development

Jika WAHA berjalan di cloud tetapi server lokal:

```bash
ngrok http 8080
# Gunakan URL ngrok sebagai webhook URL di WAHA
```

---

## Commands WhatsApp

### `/task` — Buat Task Baru

```
/task
Deploy checkout ke production
Besok jam 14:00
priority high
```

### `/today` — Task Hari Ini

```
/today
```

### `/week` — Task Minggu Ini

```
/week
```

### `/overdue` — Task yang Telat

```
/overdue
```

### `/done <id>` — Selesaikan Task

```
/done 550e8400-e29b-41d4-a716-446655440000
```

### `/delete <id>` — Hapus Task

```
/delete 550e8400-e29b-41d4-a716-446655440000
```

### `/summary` — Ringkasan Task

```
/summary
```

### `/help` — Bantuan

```
/help
```

---

## REST API

| Method | Endpoint | Keterangan |
|--------|---------|-----------|
| `GET` | `/health` | Health check |
| `GET` | `/tasks` | List semua task |
| `GET` | `/tasks/:id` | Detail task |
| `POST` | `/tasks` | Buat task baru |
| `PATCH` | `/tasks/:id` | Update task |
| `DELETE` | `/tasks/:id` | Hapus task |
| `GET` | `/summary` | Ringkasan task |
| `POST` | `/webhook/waha` | WAHA webhook endpoint |

---

## Reminder Policy

| Waktu | Event |
|-------|-------|
| 08:30 | Daily Briefing — task hari ini + overdue |
| 14:00 | Afternoon Reminder — task yang belum selesai |
| 16:30 | End of Day Summary |
| T-30m | Push notification 30 menit sebelum due time |
| Harian | Task overdue — max 1 reminder per hari (anti-spam) |

---

## Makefile Targets

```bash
make run          # Jalankan development server
make build        # Build binary ke ./bin/taskmate
make test         # Unit tests
make test-cover   # Tests + coverage HTML
make migrate-up   # Apply migrations
make migrate-down # Rollback 1 migration
make sqlc         # Generate SQLC code
make lint         # Run golangci-lint
make docker-up    # Start via Docker Compose
make docker-down  # Stop Docker services
make docker-logs  # Follow container logs
make clean        # Hapus artifacts
```

---

## Ekstensi Masa Depan

Arsitektur Clean dengan interface-based boundaries memungkinkan penambahan tanpa mengubah business layer:

| Ekstensi | Interface Target |
|----------|----------------|
| **OpenAI** | `domain.TaskParser`, `domain.ReminderAdvisor` |
| **Ollama** | `domain.TaskParser` |
| **Telegram** | `domain.WhatsAppGateway` (rename ke `MessagingGateway`) |
| **Email** | `domain.NotificationService` (new implementation) |
| **Google Calendar** | `domain.ReminderAdvisor` |
| **Trello / Jira Sync** | New `domain.ProjectSync` interface |
| **Slack / Teams** | `domain.WhatsAppGateway` |

---

## Struktur Database

```sql
messages       -- Raw WhatsApp messages
tasks          -- Task records (status, priority, due_at)
reminders      -- Per-task reminder schedule
activity_logs  -- Audit trail semua perubahan
```

---

## License

MIT
