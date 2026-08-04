package waha

// WebhookPayload is the top-level structure sent by WAHA on events.
type WebhookPayload struct {
	Event   string      `json:"event"`
	Session string      `json:"session"`
	Payload interface{} `json:"payload"`
	Me      *MeInfo     `json:"me,omitempty"`
}

// MeInfo contains info about the bot's own account.
type MeInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// MessagePayload represents a raw incoming message from WAHA.
type MessagePayload struct {
	ID        string       `json:"id"`
	Timestamp int64        `json:"timestamp"`
	From      string       `json:"from"`
	FromMe    bool         `json:"fromMe"`
	Body      string       `json:"body"`
	Type      string       `json:"type"`
	ChatID    string       `json:"chatId"`
	HasMedia  bool         `json:"hasMedia"`
	Author    string       `json:"author"`
	Data      *struct {
		Type string `json:"type"`
	} `json:"_data,omitempty"`
}

// IsIgnored returns true if the message should be skipped.
func IsIgnored(payload *MessagePayload) bool {
	if payload == nil {
		return true
	}
	// Skip messages from bot itself
	if payload.FromMe {
		return true
	}
	// Resolve message type
	msgType := payload.Type
	if msgType == "" && payload.Data != nil {
		msgType = payload.Data.Type
	}

	// Skip non-text messages
	if msgType != "chat" && msgType != "text" && msgType != "" {
		return true
	}
	// Skip if has media
	if payload.HasMedia {
		return true
	}
	// Skip empty body
	if payload.Body == "" {
		return true
	}
	return false
}
