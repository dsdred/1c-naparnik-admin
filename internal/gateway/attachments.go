package gateway

import (
	"context"

	"crypto/sha256"
	"encoding/base64"
	"mime"
	"net/http"
	"path"
	"strings"

	"naparnikadmin/internal/naparnik"
)

// File keeps payloads out of serialized history and recovery fingerprints.
type File struct {
	Name      string
	MediaType string
	Digest    [32]byte
	Data      []byte `json:"-"`
}

var extensions = map[string]string{
	"image/png": ".png", "image/jpeg": ".jpg", "image/webp": ".webp", "image/gif": ".gif",
	"application/pdf": ".pdf", "text/plain": ".txt", "text/markdown": ".md", "application/json": ".json",
	"application/xml": ".xml", "text/xml": ".xml", "text/csv": ".csv", "application/yaml": ".yaml",
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document":   ".docx",
	"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet":         ".xlsx",
	"application/vnd.openxmlformats-officedocument.presentationml.presentation": ".pptx",
}

func (t *Turn) AddFile(name, mediaType, encoded string) error {
	if len(t.Files) >= 10 {
		return NewError(422, "too_many_attachments", "До 10 вложений на сообщение")
	}
	invalid := NewError(400, "unsupported_content", "Передайте данные вложения в Base64 или data URL")
	if strings.HasPrefix(encoded, "data:") {
		prefix, payload, ok := strings.Cut(encoded[5:], ",")
		if !ok || !strings.HasSuffix(prefix, ";base64") {
			return invalid
		}
		mediaType = strings.TrimSuffix(prefix, ";base64")
		encoded = payload
	}
	if encoded == "" || strings.Contains(encoded, "://") {
		return invalid
	}
	const maxSize = 25 << 20
	if base64.StdEncoding.DecodedLen(len(encoded)) > maxSize+2 {
		return NewError(413, "file_too_large", "Размер файла превышает 25 МБ")
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(data) == 0 {
		return invalid
	}
	if len(data) > maxSize {
		return NewError(413, "file_too_large", "Размер файла превышает 25 МБ")
	}
	if mediaType == "" {
		mediaType = http.DetectContentType(data)
	}
	mediaType, _, err = mime.ParseMediaType(mediaType)
	if err != nil || !strings.Contains(mediaType, "/") {
		return invalid
	}
	name = path.Base(strings.ReplaceAll(name, "\\", "/"))
	if name == "." || name == ".." || name == "/" {
		name = "attachment"
	}
	if strings.ContainsAny(name, "\r\n\x00") {
		return invalid
	}
	if path.Ext(name) == "" {
		name += extensions[mediaType]
	}
	t.Files = append(t.Files, File{Name: name, MediaType: mediaType, Data: data, Digest: sha256.Sum256(data)})
	return nil
}

// Only upload the selected history tail, before committing any messages.
func (e *Engine) prepareAttachments(ctx context.Context, key string, groups []Turn) error {
	uploaded := make(map[[32]byte]naparnik.AttachmentRef)
	for i := range groups {
		group := &groups[i]
		if len(group.Files) == 0 {
			continue
		}
		seen := make(map[string]bool)
		for _, file := range group.Files {
			ref, ok := uploaded[file.Digest]
			if !ok {
				var err error
				ref, err = e.client.UploadAttachment(ctx, key, file.Name, file.MediaType, file.Data)
				if err != nil {
					// A missing attachment must not trigger conversation recovery.
					return FromError(err)
				}
				uploaded[file.Digest] = ref
			}
			if !seen[ref.UUID] {
				group.attachments = append(group.attachments, ref)
				seen[ref.UUID] = true
			}
		}
	}
	return nil
}
