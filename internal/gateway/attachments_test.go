package gateway

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"testing"

	"naparnikadmin/internal/naparnik"
)

func TestAddFileKeepsKnownExtension(t *testing.T) {
	var turn Turn
	if err := turn.AddFile("модуль.bsl", "application/octet-stream", base64.StdEncoding.EncodeToString([]byte("Процедура Тест()\nКонецПроцедуры"))); err != nil {
		t.Fatal(err)
	}
	if turn.Files[0].Name != "модуль.bsl" {
		t.Fatalf("name %q", turn.Files[0].Name)
	}
}

func TestAddFileAddsExtensionFromMIME(t *testing.T) {
	var turn Turn
	if err := turn.AddFile("", "image/png", base64.StdEncoding.EncodeToString([]byte("png"))); err != nil {
		t.Fatal(err)
	}
	if turn.Files[0].Name != "attachment.png" {
		t.Fatalf("name %q", turn.Files[0].Name)
	}
}

func TestAddFileAddsExtensionFromContent(t *testing.T) {
	pdf := []byte("%PDF-1.4\n1 0 obj\n<<>>\nendobj\n")
	var turn Turn
	if err := turn.AddFile("отчёт", "application/octet-stream", base64.StdEncoding.EncodeToString(pdf)); err != nil {
		t.Fatal(err)
	}
	if turn.Files[0].Name != "отчёт.pdf" {
		t.Fatalf("name %q", turn.Files[0].Name)
	}
}

func TestAddFileTreatsUTF8WithoutNameAsText(t *testing.T) {
	var turn Turn
	if err := turn.AddFile("", "application/octet-stream", base64.StdEncoding.EncodeToString([]byte("Процедура Тест()\nКонецПроцедуры\n"))); err != nil {
		t.Fatal(err)
	}
	if turn.Files[0].Name != "attachment.txt" {
		t.Fatalf("name %q", turn.Files[0].Name)
	}
}

func TestAddFileDetectsOfficeDocument(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("word/document.xml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("<w:document/>")); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	var turn Turn
	if err := turn.AddFile("", "application/octet-stream", base64.StdEncoding.EncodeToString(buf.Bytes())); err != nil {
		t.Fatal(err)
	}
	if turn.Files[0].Name != "attachment.docx" {
		t.Fatalf("name %q", turn.Files[0].Name)
	}
}

func TestFromErrorAttachmentMessages(t *testing.T) {
	err := FromError(&naparnik.Fault{Status: 409, Code: "attachment_not_ready", Message: "Attachment is still processing"})
	if err.Status != 409 || err.Message != "Напарник ещё обрабатывает файл. Повторите запрос позже." {
		t.Fatalf("%+v", err)
	}
}
