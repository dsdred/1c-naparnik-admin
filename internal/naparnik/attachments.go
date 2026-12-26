package naparnik

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"time"
)

type AttachmentRef struct {
	UUID string `json:"uuid"`
}

type attachment struct {
	AttachmentRef
	Status string `json:"status"`
}

func readAttachment(resp *http.Response) (attachment, error) {
	defer resp.Body.Close()
	var result attachment
	body := io.LimitReader(resp.Body, 1<<20)
	if resp.StatusCode/100 != 2 {
		data, _ := io.ReadAll(body)
		return result, faultFromBody(resp.StatusCode, data)
	}
	if err := json.NewDecoder(body).Decode(&result); err != nil || result.UUID == "" {
		return result, &Fault{502, "bad_response", "Некорректный ответ сервера вложений"}
	}
	return result, nil
}

// UploadAttachment returns only references ready to use in a user message.
func (c *Client) UploadAttachment(ctx context.Context, key, name, mediaType string, data []byte) (AttachmentRef, error) {
	var empty AttachmentRef
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", mime.FormatMediaType("form-data", map[string]string{"name": "file", "filename": name}))
	header.Set("Content-Type", mediaType)
	part, err := writer.CreatePart(header)
	if err != nil {
		return empty, err
	}
	if _, err = part.Write(data); err != nil {
		return empty, err
	}
	if err = writer.Close(); err != nil {
		return empty, err
	}

	ctx, cancel := context.WithTimeout(ctx, 4*time.Minute)
	defer cancel()
	resp, err := c.do(ctx, key, http.MethodPost, "/attachments?wait=true", &buf, writer.FormDataContentType(), "")
	if err != nil {
		return empty, err
	}
	file, err := readAttachment(resp)
	if err != nil {
		return empty, err
	}
	id := file.UUID
	for file.Status == "uploaded" || file.Status == "processing" {
		select {
		case <-ctx.Done():
			return empty, ctx.Err()
		case <-time.After(2 * time.Second):
		}
		resp, err = c.request(ctx, key, http.MethodGet, "/attachments/"+url.PathEscape(id), nil, "")
		if err != nil {
			return empty, err
		}
		file, err = readAttachment(resp)
		if err != nil {
			return empty, err
		}
		if file.UUID != id {
			return empty, &Fault{502, "bad_response", "Изменился идентификатор вложения"}
		}
	}
	switch file.Status {
	case "ready":
		return file.AttachmentRef, nil
	case "failed":
		return empty, &Fault{422, "attachment_processing_failed", "Напарник не смог обработать файл"}
	default:
		return empty, &Fault{502, "bad_response", "Неизвестный статус вложения"}
	}
}
