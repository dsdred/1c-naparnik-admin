package monitor

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"naparnikadmin/internal/config"
	"naparnikadmin/internal/store"
)

type budgetAlert struct {
	keyID   int64
	keyName string
	level   string
	sample  store.Sample
}

type alertDelivery struct {
	endpoint      string
	authorization string
	payload       any
}

func alertRequest(cfg *config.Config, channel string, alert budgetAlert) alertDelivery {
	switch channel {
	case "webhook":
		return alertDelivery{endpoint: cfg.AlertWebhook, payload: map[string]any{
			"key_id": alert.keyID, "level": alert.level,
			"used_5h": alert.sample.Used5h, "used_week": alert.sample.UsedWeek,
			"threshold": map[string]float64{"warn": cfg.WarnPercent, "crit": cfg.CritPercent},
			"time":      alert.sample.TS.UTC().Format(time.RFC3339),
		}}
	case "telegram":
		if cfg.AlertTelegramToken == "" || cfg.AlertTelegramChat == "" {
			return alertDelivery{}
		}
		var chatID any = cfg.AlertTelegramChat
		if id, err := strconv.ParseInt(cfg.AlertTelegramChat, 10, 64); err == nil {
			chatID = id
		}
		return alertDelivery{
			endpoint: "https://api.telegram.org/bot" + cfg.AlertTelegramToken + "/sendMessage",
			payload:  map[string]any{"chat_id": chatID, "text": alertText(cfg, alert, false)},
		}
	case "mattermost":
		if cfg.AlertMattermostURL == "" {
			return alertDelivery{}
		}
		return alertDelivery{endpoint: cfg.AlertMattermostURL, payload: map[string]string{"text": alertText(cfg, alert, true)}}
	case "yandex":
		if cfg.AlertYandexToken == "" || cfg.AlertYandexChat == "" {
			return alertDelivery{}
		}
		return alertDelivery{
			endpoint:      "https://botapi.messenger.yandex.net/bot/v1/messages/sendText/",
			authorization: "OAuth " + cfg.AlertYandexToken,
			payload: map[string]any{
				"chat_id": cfg.AlertYandexChat, "text": alertText(cfg, alert, true),
				"important": alert.level == "crit", "disable_web_page_preview": true,
			},
		}
	default:
		return alertDelivery{}
	}
}

func alertText(cfg *config.Config, alert budgetAlert, markdown bool) string {
	if alert.level == "test" {
		return "Naparnik Admin · тестовое уведомление\nКанал получает уведомления о расходе лимитов."
	}
	title, threshold := "Предупреждение о расходе лимита", cfg.WarnPercent
	if alert.level == "crit" {
		title, threshold = "Критический расход лимита", cfg.CritPercent
	}
	name := fmt.Sprintf("#%d", alert.keyID)
	if cleaned := strings.Join(strings.Fields(alert.keyName), " "); cleaned != "" {
		runes := []rune(cleaned)
		name = string(runes[:min(len(runes), 120)])
	}
	if markdown {
		title = "**" + title + "**"
		// Название ключа выводится как текст. Оно не должно создавать ссылки или упоминания.
		name = strings.NewReplacer("@", "＠", "\\", "\\\\", "`", "\\`", "*", "\\*", "_", "\\_", "[", "\\[", "]", "\\]", "<", "&lt;", ">", "&gt;", "~", "\\~").Replace(name)
	}
	text := fmt.Sprintf("Naparnik Admin · %s\nКлюч: %s\nЗа 5 часов: %.1f%% · за неделю: %.1f%%\nПорог: %g%%",
		title, name, alert.sample.Used5h, alert.sample.UsedWeek, threshold)
	if reset := alert.sample.Reset5h; reset != nil {
		text += "\nСброс 5-часового окна: " + reset.UTC().Format("02.01 15:04 UTC")
	}
	if reset := alert.sample.ResetWk; reset != nil {
		text += "\nСброс недельного окна: " + reset.UTC().Format("02.01 15:04 UTC")
	}
	return text
}

func (p *Poller) sendAlert(ctx context.Context, channel string, delivery alertDelivery) error {
	data, err := json.Marshal(delivery.payload)
	if err != nil {
		return errors.New("не удалось сформировать уведомление")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, delivery.endpoint, bytes.NewReader(data))
	if err != nil {
		return errors.New("неверный адрес канала")
	}
	req.Header.Set("Content-Type", "application/json")
	if delivery.authorization != "" {
		req.Header.Set("Authorization", delivery.authorization)
	}
	client := p.alertClient
	if channel == "webhook" {
		// Сохраняем прежнюю обработку редиректов универсального вебхука.
		legacy := *client
		legacy.CheckRedirect = nil
		client = &legacy
	}
	resp, err := client.Do(req)
	if err != nil {
		// Ошибки net/http могут содержать полный URL с токеном или ключом вебхука.
		return errors.New("не удалось подключиться к каналу или истёк таймаут")
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("канал ответил HTTP %d", resp.StatusCode)
	}
	if channel == "telegram" || channel == "yandex" {
		var result struct{ OK bool }
		if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&result); err != nil || !result.OK {
			return errors.New("сервис не подтвердил отправку")
		}
	}
	return nil
}

// TestAlert отправляет одно тестовое уведомление без сохранения настроек и состояния порогов.
func (p *Poller) TestAlert(ctx context.Context, cfg *config.Config, channel string) error {
	delivery := alertRequest(cfg, channel, budgetAlert{
		level: "test", sample: store.Sample{TS: time.Now()},
	})
	if delivery.endpoint == "" {
		return errors.New("канал не настроен. Укажите параметры и повторите проверку")
	}
	return p.sendAlert(ctx, channel, delivery)
}
