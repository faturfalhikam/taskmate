package waha

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/bimasaktiproject/taskmate/internal/config"
	"go.uber.org/zap"
)

// Client implements domain.WhatsAppGateway using the WAHA REST API.
type Client struct {
	httpClient *http.Client
	cfg        config.WAHAConfig
	log        *zap.Logger
}

// New creates a new WAHA API client.
func New(cfg config.WAHAConfig, log *zap.Logger) *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 15 * time.Second},
		cfg:        cfg,
		log:        log,
	}
}

type sendMessageRequest struct {
	ChatID  string      `json:"chatId"`
	Text    string      `json:"text,omitempty"`
	Session string      `json:"session"`
	Reply   interface{} `json:"reply,omitempty"`
}

type sendMessageResponse struct {
	ID string `json:"id"`
}

// SendMessage sends a text message to the specified chat via WAHA API.
func (c *Client) SendMessage(ctx context.Context, chatID, text string) error {
	payload := sendMessageRequest{
		ChatID:  chatID,
		Text:    text,
		Session: c.cfg.Session,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("waha: marshal request: %w", err)
	}

	url := fmt.Sprintf("%s/api/sendText", c.cfg.BaseURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("waha: create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if c.cfg.APIKey != "" {
		req.Header.Set("X-Api-Key", c.cfg.APIKey)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("waha: send request: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		c.log.Error("waha: send message failed",
			zap.Int("status", resp.StatusCode),
			zap.String("body", string(respBody)),
			zap.String("chat_id", chatID),
		)
		return fmt.Errorf("waha: unexpected status %d: %s", resp.StatusCode, string(respBody))
	}

	c.log.Info("waha: message sent",
		zap.String("chat_id", chatID),
		zap.Int("text_len", len(text)),
	)
	return nil
}

// SendToGroup sends a message to the configured group.
func (c *Client) SendToGroup(ctx context.Context, text string) error {
	return c.SendMessage(ctx, c.cfg.GroupID, text)
}
