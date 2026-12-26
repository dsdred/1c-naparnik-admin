package app_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"naparnikadmin/internal/naparnik"
)

func TestAttachmentProtocols(t *testing.T) {
	for _, tc := range []struct{ path, body, filename string }{
		{"/v1/chat/completions", `{"messages":[{"role":"user","content":[{"type":"text","text":"read"},{"type":"image_url","image_url":{"url":"data:image/png;base64,YQ=="}}]}]}`, "attachment.png"},
		{"/v1/responses", `{"input":[{"role":"user","content":[{"type":"input_text","text":"read"},{"type":"input_file","filename":"модуль.bsl","file_data":"YQ=="}]}]}`, "модуль.bsl"},
		{"/v1/messages", `{"messages":[{"role":"user","content":[{"type":"text","text":"read"},{"type":"document","source":{"type":"base64","media_type":"application/pdf","data":"YQ=="}}]}]}`, "attachment.pdf"},
		{"/v1beta/models/naparnik:generateContent", `{"contents":[{"parts":[{"text":"read"},{"inlineData":{"mimeType":"image/jpeg","data":"YQ=="}}]}]}`, "attachment.jpg"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			var posts, uploads atomic.Int32
			f := newFileFixture(t, "final", func(w http.ResponseWriter, r *http.Request) {
				var body naparnik.MessageRequest
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
					return
				}
				if posts.Add(1) == 1 {
					if body.Role != "user" || body.Content != "read" || len(body.Attachments) != 1 || body.Attachments[0].UUID != "file1" {
						t.Errorf("message %+v", body)
					}
					fmt.Fprint(w, "data: "+`{"uuid":"assistant1","role":"assistant","finished":true,"content":{"tool_calls":[{"id":"read1","function":{"name":"ReadResource","arguments":"{}"}}]}}`+"\n\n")
					return
				}
				data, _ := json.Marshal(body.Content)
				if body.Role != "tool" || len(body.Attachments) != 0 || body.ParentUUID == nil || *body.ParentUUID != "assistant1" || !strings.Contains(string(data), `"status":"accepted"`) {
					t.Errorf("tool %+v", body)
				}
				fmt.Fprint(w, "data: "+finished+"\n\n")
			}, func(w http.ResponseWriter, r *http.Request) {
				uploads.Add(1)
				if r.Method != "POST" || r.URL.Query().Get("wait") != "true" || r.Header.Get("Authorization") != "Bearer upstream-fixture" {
					t.Error("wrong upload request")
				}
				file, h, err := r.FormFile("file")
				if err != nil {
					t.Error(err)
					return
				}
				defer file.Close()
				data, _ := io.ReadAll(file)
				if h.Filename != tc.filename || string(data) != "a" {
					t.Errorf("file %q %q", h.Filename, data)
				}
				io.WriteString(w, `{"uuid":"file1","status":"ready"}`)
			})
			w := request(f.gateway, "POST", tc.path, tc.body, token, "files")
			if w.Code != 200 || uploads.Load() != 1 || posts.Load() != 2 || !strings.Contains(w.Body.String(), "ready") {
				t.Fatalf("%d %s", w.Code, w.Body)
			}
		})
	}
}

func TestAttachmentProcessingFailed(t *testing.T) {
	f := newFileFixture(t, "final", func(http.ResponseWriter, *http.Request) { t.Error("unexpected message") }, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			io.WriteString(w, `{"uuid":"file1","status":"processing"}`)
			return
		}
		if r.URL.Path != "/attachments/file1" || r.Method != "GET" {
			t.Error(r.URL.Path)
		}
		io.WriteString(w, `{"uuid":"file1","status":"failed"}`)
	})
	w := request(f.gateway, "POST", "/v1/chat/completions", `{"messages":[{"role":"user","content":[{"type":"file","file":{"filename":"a.txt","file_data":"YQ=="}}]}]}`, token, "files")
	if w.Code != 400 || !strings.Contains(w.Body.String(), "attachment_processing_failed") || f.conversations.Load() != 0 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}

func TestAttachmentHistory(t *testing.T) {
	var uploads, posts atomic.Int32
	f := newFileFixture(t, "final", func(w http.ResponseWriter, r *http.Request) {
		var body naparnik.MessageRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
			return
		}
		switch posts.Add(1) {
		case 1:
			if len(body.Attachments) != 1 || body.Content != "read" {
				t.Errorf("first message %+v", body)
			}
		case 2:
			if len(body.Attachments) != 0 || body.Content != "next" || body.ParentUUID == nil || *body.ParentUUID != "answer" {
				t.Errorf("followup %+v", body)
			}
		}
		fmt.Fprint(w, "data: "+finished+"\n\n")
	}, func(w http.ResponseWriter, r *http.Request) {
		uploads.Add(1)
		io.WriteString(w, `{"uuid":"file1","status":"ready"}`)
	})
	const first = `{"role":"user","content":[{"type":"input_text","text":"read"},{"type":"input_image","image_url":"data:image/png;base64,YQ=="},{"type":"input_image","image_url":"data:image/png;base64,YQ=="}]}`
	for _, tail := range []string{"", `,{"role":"assistant","content":"ready"},{"role":"user","content":"next"}`} {
		w := request(f.gateway, "POST", "/v1/responses", `{"input":[`+first+tail+`]}`, token, "history")
		if w.Code != 200 {
			t.Fatalf("%d %s", w.Code, w.Body)
		}
	}
	if uploads.Load() != 1 || posts.Load() != 2 {
		t.Fatalf("uploads=%d posts=%d", uploads.Load(), posts.Load())
	}
}
