// Package protocol handles content shared by OpenAI Chat and Responses.
package protocol

import (
	"encoding/json"
	"strings"

	"naparnikadmin/internal/gateway"
)

type filePart struct {
	Filename string `json:"filename"`
	Data     string `json:"file_data"`
}

func Content(raw json.RawMessage, user bool) (gateway.Turn, error) {
	var turn gateway.Turn
	if len(raw) == 0 || json.Unmarshal(raw, &turn.Text) == nil {
		return turn, nil
	}
	var parts []struct {
		Type     string
		Text     string
		ImageURL json.RawMessage `json:"image_url"`
		File     filePart
		filePart
	}
	if err := json.Unmarshal(raw, &parts); err != nil {
		return turn, gateway.NewError(400, "invalid_request_error", "Неизвестный формат content")
	}
	var b strings.Builder
	for _, p := range parts {
		switch p.Type {
		case "text", "input_text", "output_text", "":
			if b.Len() > 0 {
				b.WriteByte('\n')
			}
			b.WriteString(p.Text)
			continue
		case "image_url":
			var image struct{ URL string }
			if err := json.Unmarshal(p.ImageURL, &image); err == nil {
				p.Data = image.URL
			}
		case "input_image":
			if err := json.Unmarshal(p.ImageURL, &p.Data); err != nil {
				p.Data = ""
			}
		case "file":
			p.filePart = p.File
		case "input_file":
		default:
			return turn, gateway.NewError(400, "unsupported_content", "Неподдерживаемый тип содержимого")
		}
		if !user {
			return turn, gateway.NewError(400, "unsupported_content", "Вложения доступны только пользователю")
		}
		if err := turn.AddFile(p.Filename, "", p.Data); err != nil {
			return turn, err
		}
	}
	turn.Text = b.String()
	return turn, nil
}
