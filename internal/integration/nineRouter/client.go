// Package nineRouter provides an OpenAI-compatible chat client that connects
// to the 9Router gateway (https://9router.com) running at localhost:20128.
//
// 9Router supports multiple sessions/accounts per provider and smart 3-tier
// fallback, so a single endpoint gives you Claude, Gemini, GPT, etc. with
// automatic switching on quota exhaustion.
package nineRouter

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"go.uber.org/zap"
)

// Config holds 9Router client configuration.
type Config struct {
	// BaseURL is the 9Router endpoint, e.g. "http://localhost:20128/v1"
	BaseURL string
	// APIKey is optional; 9Router often works without one locally.
	APIKey string
	// Model is the model to use, e.g. "gpt-4o", "claude-opus-4-5", "gemini-2.0-flash"
	Model string
	// SystemPrompt is injected as the system message for every conversation.
	SystemPrompt string
	// MaxHistory is the maximum number of messages to keep per chat (excluding system).
	MaxHistory int
	// Timeout for each API call.
	Timeout time.Duration
}

// Message is an OpenAI-style chat message.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// chatHistory holds the conversation history for a single chat/group.
type chatHistory struct {
	mu       sync.Mutex
	messages []Message
}

func (h *chatHistory) append(msg Message, maxHistory int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.messages = append(h.messages, msg)
	// Trim oldest messages when over limit (keep pairs: user+assistant)
	if maxHistory > 0 && len(h.messages) > maxHistory {
		excess := len(h.messages) - maxHistory
		h.messages = h.messages[excess:]
	}
}

func (h *chatHistory) snapshot() []Message {
	h.mu.Lock()
	defer h.mu.Unlock()
	cp := make([]Message, len(h.messages))
	copy(cp, h.messages)
	return cp
}

// Client is a thread-safe 9Router / OpenAI-compatible chat client.
type Client struct {
	cfg        Config
	httpClient *http.Client
	log        *zap.Logger

	histMu   sync.RWMutex
	histories map[string]*chatHistory // key: chatID
}

// New creates a new 9Router client.
func New(cfg Config, log *zap.Logger) *Client {
	if cfg.MaxHistory <= 0 {
		cfg.MaxHistory = 40 // keep last 20 user+assistant pairs
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 60 * time.Second
	}
	return &Client{
		cfg:       cfg,
		httpClient: &http.Client{Timeout: cfg.Timeout},
		log:       log,
		histories: make(map[string]*chatHistory),
	}
}

// Enabled returns true if a valid base URL is configured.
func (c *Client) Enabled() bool {
	return c.cfg.BaseURL != ""
}

// getOrCreateHistory returns the chat history for a given chatID.
func (c *Client) getOrCreateHistory(chatID string) *chatHistory {
	c.histMu.RLock()
	h, ok := c.histories[chatID]
	c.histMu.RUnlock()
	if ok {
		return h
	}

	c.histMu.Lock()
	defer c.histMu.Unlock()
	// Double-check after acquiring write lock
	if h, ok = c.histories[chatID]; ok {
		return h
	}
	h = &chatHistory{}
	c.histories[chatID] = h
	return h
}

// Chat sends a user message to 9Router and returns the assistant reply.
// It maintains per-chatID conversation history automatically.
func (c *Client) Chat(ctx context.Context, chatID, userText string) (string, error) {
	hist := c.getOrCreateHistory(chatID)

	// Append user message to history
	userMsg := Message{Role: "user", Content: userText}
	hist.append(userMsg, c.cfg.MaxHistory)

	// Build messages: system + history
	messages := c.buildMessages(hist.snapshot())

	// Call 9Router
	reply, err := c.callAPI(ctx, messages)
	if err != nil {
		// On error, remove the user message we just appended so history stays clean
		hist.mu.Lock()
		if len(hist.messages) > 0 {
			hist.messages = hist.messages[:len(hist.messages)-1]
		}
		hist.mu.Unlock()
		return "", fmt.Errorf("9router chat: %w", err)
	}

	// Append assistant reply to history
	hist.append(Message{Role: "assistant", Content: reply}, c.cfg.MaxHistory)

	return reply, nil
}

// ResetHistory clears the conversation history for a chat.
func (c *Client) ResetHistory(chatID string) {
	c.histMu.Lock()
	delete(c.histories, chatID)
	c.histMu.Unlock()
}

// buildMessages prepends the system prompt to the history snapshot.
func (c *Client) buildMessages(history []Message) []Message {
	msgs := make([]Message, 0, 1+len(history))
	if c.cfg.SystemPrompt != "" {
		msgs = append(msgs, Message{Role: "system", Content: c.cfg.SystemPrompt})
	}
	msgs = append(msgs, history...)
	return msgs
}

// callAPI performs the OpenAI-compatible POST /chat/completions request.
func (c *Client) callAPI(ctx context.Context, messages []Message) (string, error) {
	reqBody := map[string]interface{}{
		"model":    c.cfg.Model,
		"messages": messages,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	url := c.cfg.BaseURL + "/chat/completions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.cfg.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)
	}

	c.log.Debug("9router: sending request",
		zap.String("url", url),
		zap.String("model", c.cfg.Model),
		zap.Int("messages", len(messages)),
	)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("http request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("9router returned %d: %s", resp.StatusCode, string(respBody))
	}

	// Parse OpenAI-style response
	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error,omitempty"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", fmt.Errorf("parse response: %w", err)
	}
	if result.Error != nil {
		return "", fmt.Errorf("api error: %s", result.Error.Message)
	}
	if len(result.Choices) == 0 || result.Choices[0].Message.Content == "" {
		return "", fmt.Errorf("empty response from 9router")
	}

	return result.Choices[0].Message.Content, nil
}
