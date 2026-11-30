package gateway

import (
	"context"
	"net/http"
	"time"

	"naparnikadmin/internal/naparnik"
	"naparnikadmin/internal/secrets"
)

type SessionCompactRequest struct {
	TokenID      int64  `json:"token_id"`
	Protocol     string `json:"protocol"`
	SessionID    string `json:"session_id"`
	Conversation string `json:"conversation"`
	Instruction  string `json:"instruction"`
}

type SessionCompactResult struct {
	Status string                `json:"status"`
	Before *naparnik.ContextInfo `json:"before,omitempty"`
	After  *naparnik.ContextInfo `json:"after,omitempty"`
}

// CompactSession coordinates an administrative compact with the session's IDE requests.
// The 1C endpoint operates on a conversation, so both measurements use latest.
func (e *Engine) CompactSession(ctx context.Context, req SessionCompactRequest, cipher *secrets.Cipher) (SessionCompactResult, error) {
	var result SessionCompactResult
	unlock, err := e.lockSession(ctx, sessionLockKey(req.TokenID, req.Protocol, req.SessionID), nil)
	if err != nil {
		return result, err
	}
	defer unlock()
	gate := e.activeSessions()
	if err := gate.Acquire(ctx, 1); err != nil {
		return result, err
	}
	defer gate.Release(1)
	binding, err := e.store.GetSession(ctx, req.TokenID, req.Protocol, req.SessionID)
	if err != nil {
		return result, err
	}
	if binding.Conversation != req.Conversation {
		return result, NewError(http.StatusConflict, "conversation_changed", "Привязка изменилась. Откройте карточку диалога заново.")
	}
	if binding.PendingJSON != "" {
		return result, recoveryPending("Сначала завершите восстановление сессии в IDE.")
	}
	enc, err := e.store.KeySecretForToken(ctx, binding.TokenID)
	if err != nil {
		return result, err
	}
	key, err := cipher.Decrypt(enc)
	if err != nil {
		return result, err
	}
	ctx = e.client.PinEndpoint(ctx)
	result.Before = e.measureLatestContext(ctx, key, binding.Conversation)
	if err := ctx.Err(); err != nil {
		return result, err
	}
	// Once sent, the upstream operation may continue if the browser disconnects.
	// Keep holding the session lock until the answer or our original deadline.
	deadline, hasDeadline := ctx.Deadline()
	if !hasDeadline {
		deadline = time.Now().Add(e.cfg.Snapshot().RequestTimeout.D())
	}
	operation, cancel := context.WithDeadline(context.WithoutCancel(ctx), deadline)
	defer cancel()
	result.Status, err = e.client.Compact(operation, key, binding.Conversation, req.Instruction)
	if err != nil {
		return result, err
	}
	switch result.Status {
	case "compact_finished", "compact_limited":
		result.After = e.measureLatestContext(operation, key, binding.Conversation)
		return result, nil
	default:
		return result, NewError(http.StatusBadGateway, "compact_unknown", "1С вернула неизвестный результат сжатия")
	}
}

func (e *Engine) measureLatestContext(ctx context.Context, key, conversation string) *naparnik.ContextInfo {
	read, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	info, err := e.client.ContextTokens(read, key, conversation, "latest")
	if err != nil || info.TokenCount < 0 || info.MaxContextLength <= 0 {
		return nil
	}
	return info
}
