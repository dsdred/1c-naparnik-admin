package openai

import (
	"encoding/json"
	"strings"
	"testing"

	"naparnikadmin/internal/gateway"
	"naparnikadmin/internal/protocol"
)

func TestContentTextString(t *testing.T) {
	turn, err := protocol.Content(json.RawMessage(`"привет"`), true)
	if err != nil || turn.Text != "привет" || len(turn.Files) != 0 {
		t.Fatalf("turn=%v err=%v", turn, err)
	}
}

func TestContentTextParts(t *testing.T) {
	raw := json.RawMessage(`[{"type":"text","text":"раз"},{"type":"text","text":"два"},{"type":"image_url","image_url":{"url":"data:image/png;base64,YQ=="}}]`)
	turn, err := protocol.Content(raw, true)
	if err != nil || turn.Text != "раз\nдва" || len(turn.Files) != 1 {
		t.Fatalf("turn=%v err=%v", turn, err)
	}
}

func TestNormalizeChat(t *testing.T) {
	req := &chatRequest{
		Messages: []chatMessage{
			{Role: "system", Content: json.RawMessage(`"будь краток"`)},
			{Role: "user", Content: json.RawMessage(`"вопрос"`)},
			{Role: "assistant", Content: json.RawMessage(`"ответ"`), ToolCalls: []chatToolCall{
				{ID: "call-1", Type: "function", Function: struct {
					Name      string `json:"name"`
					Arguments string `json:"arguments"`
				}{Name: "read_file", Arguments: `{"path":"a.txt"}`}},
			}},
			{Role: "tool", Content: json.RawMessage(`"содержимое"`), ToolCallID: "call-1"},
		},
		Tools: []chatTool{{
			Type: "function",
			Function: struct {
				Name        string `json:"name"`
				Description string `json:"description"`
				Parameters  any    `json:"parameters"`
			}{Name: "read_file", Description: "читает файл", Parameters: map[string]any{"type": "object"}},
		}},
	}
	system, turns, tools, err := normalizeChat(req)
	if err != nil {
		t.Fatal(err)
	}
	if system != "будь краток" {
		t.Fatalf("system: %q", system)
	}
	if len(turns) != 3 {
		t.Fatalf("ожидалось 3 турна, получено %d: %+v", len(turns), turns)
	}
	if turns[1].Role != gateway.RoleAssistant || len(turns[1].Calls) != 1 || turns[1].Calls[0].Function.Name != "read_file" {
		t.Fatalf("assistant-турн разобран неверно: %+v", turns[1])
	}
	if turns[2].Role != gateway.RoleTool || turns[2].Results[0].ToolCallID != "call-1" {
		t.Fatalf("tool-турн разобран неверно: %+v", turns[2])
	}
	if len(tools) != 1 || tools[0].Name != "read_file" {
		t.Fatalf("инструменты: %+v", tools)
	}
}

func TestNormalizeChatRejectsRemoteMedia(t *testing.T) {
	req := &chatRequest{Messages: []chatMessage{
		{Role: "user", Content: json.RawMessage(`[{"type":"image_url","image_url":{"url":"http://x"}}]`)},
	}}
	_, _, _, err := normalizeChat(req)
	if err == nil || !strings.Contains(err.Error(), "вложения") {
		t.Fatalf("ожидалась ошибка про вложения, получено %v", err)
	}
}

func TestBuildCompletion(t *testing.T) {
	reply := &gateway.Reply{Parts: []gateway.Part{{Text: "ответ"}}}
	out := buildCompletion("naparnik", reply)
	if out["object"] != "chat.completion" {
		t.Fatalf("object: %v", out["object"])
	}
	choices := out["choices"].([]any)
	msg := choices[0].(map[string]any)["message"].(map[string]any)
	if msg["content"] != "ответ" {
		t.Fatalf("content: %v", msg["content"])
	}
}

func TestBuildCompletionReasoning(t *testing.T) {
	reply := &gateway.Reply{Parts: []gateway.Part{{Text: "ответ", Reasoning: "думаю"}}}
	out := buildCompletion("naparnik", reply)
	choice := out["choices"].([]any)[0].(map[string]any)
	msg := choice["message"].(map[string]any)
	if msg["reasoning_content"] != "думаю" {
		t.Fatalf("reasoning_content: %v", msg["reasoning_content"])
	}
	if msg["content"] != "ответ" {
		t.Fatalf("content: %v", msg["content"])
	}
}

func TestChunkJSONHasRole(t *testing.T) {
	// Первый чанк потока обязан нести роль: клиенты строят по нему сообщение.
	out := chunkJSON("chatcmpl-test", 123, "naparnik", map[string]any{"role": "assistant", "content": ""}, nil, nil)
	if !strings.Contains(out, `"role":"assistant"`) {
		t.Fatalf("в чанке нет роли: %s", out)
	}
}
