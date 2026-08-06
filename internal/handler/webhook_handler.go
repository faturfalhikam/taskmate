package handler

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/bimasaktiproject/taskmate/internal/domain"
	"github.com/bimasaktiproject/taskmate/internal/integration/waha"
	"github.com/bimasaktiproject/taskmate/pkg/response"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// WebhookHandler handles incoming WAHA webhook events.
type WebhookHandler struct {
	messageSvc domain.MessageService
	botPhone   string
	log        *zap.Logger
}

// NewWebhookHandler creates a new WebhookHandler.
func NewWebhookHandler(messageSvc domain.MessageService, botPhone string, log *zap.Logger) *WebhookHandler {
	return &WebhookHandler{messageSvc: messageSvc, botPhone: botPhone, log: log}
}

// Handle processes POST /webhook/waha
func (h *WebhookHandler) Handle(c *gin.Context) {
	rawBody, err := io.ReadAll(c.Request.Body)
	if err != nil {
		h.log.Error("webhook: failed to read body", zap.Error(err))
		response.BadRequest(c, "cannot read body")
		return
	}

	h.log.Debug("webhook received", zap.String("body", string(rawBody)))

	// Parse event type first
	var envelope struct {
		Event   string          `json:"event"`
		Session string          `json:"session"`
		Payload json.RawMessage `json:"payload"`
	}
	if err := json.Unmarshal(rawBody, &envelope); err != nil {
		h.log.Warn("webhook: cannot parse envelope", zap.Error(err))
		c.Status(http.StatusOK) // acknowledge anyway
		return
	}

	// Only handle message events.
	// WAHA sends both "message" and "message.any" for every incoming message.
	// We only process "message" to avoid double-processing.
	if envelope.Event != "message" {
		c.Status(http.StatusOK)
		return
	}

	var payload waha.MessagePayload
	if err := json.Unmarshal(envelope.Payload, &payload); err != nil {
		h.log.Warn("webhook: cannot parse message payload", zap.Error(err))
		c.Status(http.StatusOK)
		return
	}

	if waha.IsIgnored(&payload) {
		h.log.Debug("webhook: ignoring message",
			zap.String("type", payload.Type),
			zap.Bool("from_me", payload.FromMe),
		)
		c.Status(http.StatusOK)
		return
	}

	text := payload.Body
	msgType := domain.MessageTypeText
	msg := &domain.Message{
		MessageID: payload.ID,
		ChatID:    payload.ChatID,
		Sender:    payload.Author,
		Text:      &text,
		Type:      msgType,
		CreatedAt: time.Unix(payload.Timestamp, 0),
		RawJSON:   json.RawMessage(rawBody),
	}

	if msg.Sender == "" {
		msg.Sender = payload.From
	}

	ctx := context.Background()
	if err := h.messageSvc.ProcessIncoming(ctx, msg); err != nil {
		h.log.Error("webhook: process incoming failed", zap.Error(err))
	}

	c.Status(http.StatusOK)
}
