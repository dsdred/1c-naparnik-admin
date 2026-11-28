package monitor

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"naparnikadmin/internal/config"
	"naparnikadmin/internal/store"
)

type alertTransport func(*http.Request) (*http.Response, error)

func (f alertTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestBudgetAlertsFanOutOnThresholdChanges(t *testing.T) {
	cfg := config.Default()
	cfg.AlertTelegramToken, cfg.AlertTelegramChat = "123456:fixture", "-100123"
	cfg.AlertMattermostURL = "https://mattermost.example/hooks/fixture"
	cfg.AlertYandexToken, cfg.AlertYandexChat = "fixture-yandex", "0/0/demo"
	cfg.AlertWebhook = "https://hooks.example/legacy"
	st, err := store.Open(filepath.Join(t.TempDir(), "alerts.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	p := New(st, nil, nil, config.NewRuntime(cfg), slog.New(slog.NewTextHandler(io.Discard, nil)))
	var mutex sync.Mutex
	delivered := map[string][]map[string]any{}
	p.alertClient.Transport = alertTransport(func(r *http.Request) (*http.Response, error) {
		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			return nil, err
		}
		mutex.Lock()
		delivered[r.URL.Host] = append(delivered[r.URL.Host], payload)
		mutex.Unlock()
		if r.URL.Host == "api.telegram.org" && r.URL.Path != "/bot123456:fixture/sendMessage" {
			t.Error("unexpected Telegram method")
		}
		if r.URL.Host == "botapi.messenger.yandex.net" {
			if r.URL.Path != "/bot/v1/messages/sendText/" || r.Header.Get("Authorization") != "OAuth fixture-yandex" {
				t.Error("unexpected Yandex method or authentication")
			}
		} else if r.Header.Get("Authorization") != "" {
			t.Error("Yandex credentials were sent to a different channel")
		}
		if r.URL.Host == "mattermost.example" {
			return &http.Response{StatusCode: 503, Body: io.NopCloser(strings.NewReader("error"))}, nil
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"ok":true}`))}, nil
	})
	for _, percent := range []float64{10, 81, 83, 96, 97} {
		p.checkAlerts(t.Context(), 7, store.Sample{Used5h: percent, TS: time.Now()})
	}
	for _, host := range []string{"api.telegram.org", "mattermost.example", "botapi.messenger.yandex.net", "hooks.example"} {
		if n := len(delivered[host]); n != 2 {
			t.Fatalf("%s received %d alerts, want 2", host, n)
		}
	}
	telegram := delivered["api.telegram.org"]
	if telegram[0]["chat_id"] != float64(-100123) || !strings.Contains(telegram[0]["text"].(string), "Предупреждение") ||
		!strings.Contains(telegram[1]["text"].(string), "Критический") {
		t.Fatal("Telegram payload didn't include the chat and both severity labels")
	}
	if got := delivered["mattermost.example"][0]["text"]; !strings.Contains(got.(string), "**Предупреждение") {
		t.Fatal("Mattermost payload didn't contain formatted text")
	}
	yandex := delivered["botapi.messenger.yandex.net"]
	if yandex[0]["chat_id"] != "0/0/demo" || yandex[0]["important"] != false || yandex[1]["important"] != true {
		t.Fatal("Yandex payload didn't include chat ID and severity")
	}
	if got := delivered["hooks.example"][1]; got["key_id"] != float64(7) || got["level"] != "crit" || got["used_5h"] != float64(96) {
		t.Fatalf("legacy payload changed: %+v", got)
	}
}

func TestYandexTestAlertUsesDraftCredentials(t *testing.T) {
	cfg := config.Default()
	p := New(nil, nil, nil, config.NewRuntime(cfg), nil)
	draft := *cfg
	draft.AlertYandexToken, draft.AlertYandexChat = "fixture-only", "0/0/draft"
	p.alertClient.Transport = alertTransport(func(r *http.Request) (*http.Response, error) {
		var body struct {
			ChatID string `json:"chat_id"`
			Text   string `json:"text"`
		}
		if r.Header.Get("Authorization") != "OAuth fixture-only" || json.NewDecoder(r.Body).Decode(&body) != nil ||
			body.ChatID != "0/0/draft" || !strings.Contains(body.Text, "тестовое уведомление") {
			t.Error("unexpected Yandex draft test payload")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"ok":true,"message_id":1}`))}, nil
	})
	if err := p.TestAlert(t.Context(), &draft, "yandex"); err != nil {
		t.Fatal(err)
	}
	if p.cfg.Snapshot().AlertYandexToken != "" {
		t.Fatal("test delivery stored the draft token")
	}
}

func TestAlertDeliveryDoesNotExposeURL(t *testing.T) {
	cfg := config.Default()
	cfg.AlertTelegramToken, cfg.AlertTelegramChat = "123456:fixture", "@alerts"
	p := New(nil, nil, nil, config.NewRuntime(cfg), nil)
	p.alertClient.Transport = alertTransport(func(r *http.Request) (*http.Response, error) {
		return nil, errors.New(r.URL.String())
	})
	err := p.TestAlert(t.Context(), cfg, "telegram")
	if err == nil || strings.Contains(err.Error(), cfg.AlertTelegramToken) {
		t.Fatal("failed Telegram delivery must not expose the bot token")
	}
	p.alertClient.Transport = alertTransport(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"ok":false}`))}, nil
	})
	if err := p.TestAlert(t.Context(), cfg, "telegram"); err == nil {
		t.Fatal("Telegram reported failure in the response body")
	}
}
