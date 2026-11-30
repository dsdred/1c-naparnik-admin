package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"naparnikadmin/internal/config"
	"naparnikadmin/internal/store"
)

func TestSessionConversationShowsBoundBranchWithoutMutatingIt(t *testing.T) {
	a, _ := newConfigTestApp(t)
	ctx := t.Context()
	const key = "upstream-fixture-secret"
	var calls atomic.Int64
	var missing atomic.Bool
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Method != http.MethodGet || r.URL.Path != "/conversations/dialog-fixture" || r.Header.Get("Authorization") != "Bearer "+key {
			t.Errorf("unexpected upstream request: %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
			return
		}
		if missing.Load() {
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"error":"upstream-fixture-secret","error_type":"resource_not_found"}`)
			return
		}
		fmt.Fprintf(w, `{"title":"Пример ветвления","details":{"programming_language":"1c"},"messages":[
			{"uuid":"root","role":"user","content":"вопрос"},
			{"uuid":"other","parent_uuid":"root","role":"assistant","content":{"content":"другая ветка"}},
			{"uuid":"call","parent_uuid":"root","role":"assistant","content":{"content":"смотрю","tool_calls":[{"function":{"name":"lookup","arguments":"fixture-private-args"}}]}},
			{"uuid":"result","parent_uuid":"call","role":"tool","content":{"tool_call_id":"test-call","status":"ok","content":"fixture-private-result"}},
			{"uuid":"answer","parent_uuid":"result","role":"assistant","content":{"content":%q}}
		]}`, strings.Repeat("а", 4100))
	}))
	defer upstream.Close()
	if err := a.Cfg.Update(func(cfg *config.Config) error { cfg.UpstreamBase = upstream.URL; return nil }); err != nil {
		t.Fatal(err)
	}
	enc, err := a.Cipher.Encrypt(key)
	if err != nil {
		t.Fatal(err)
	}
	keyID, err := a.Store.CreateKey(ctx, "fixture", "hint", enc)
	if err != nil {
		t.Fatal(err)
	}
	tokenID, err := a.Store.CreateToken(ctx, store.Token{KeyID: keyID, Name: "fixture", Enabled: true}, "fixture-hash", "")
	if err != nil {
		t.Fatal(err)
	}
	session := store.Session{TokenID: tokenID, Protocol: "openai", SessionID: "fixture/a & b", Conversation: "dialog-fixture", Parent: "answer", PendingJSON: `{"fixture-private-pending":true}`}
	if err := a.Store.SaveSession(ctx, session); err != nil {
		t.Fatal(err)
	}
	q := url.Values{"token_id": {fmt.Sprint(tokenID)}, "protocol": {session.Protocol}, "session_id": {session.SessionID}}
	path := "/api/sessions/conversation?" + q.Encode()
	admin, cookie := settingsTestLogin(t, a)
	if w := settingsRequest(admin, http.MethodGet, path, "", nil); w.Code != http.StatusUnauthorized || calls.Load() != 0 {
		t.Fatalf("anonymous request: HTTP %d, upstream calls %d", w.Code, calls.Load())
	}
	w := settingsRequest(admin, http.MethodGet, path+"&conversation=other-dialog", "", cookie)
	if w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "no-store" || calls.Load() != 1 {
		t.Fatalf("conversation: HTTP %d, upstream calls %d, body %s", w.Code, calls.Load(), w.Body)
	}
	for _, private := range []string{key, "fixture-private-args", "fixture-private-result", "fixture-private-pending"} {
		if strings.Contains(w.Body.String(), private) {
			t.Fatalf("response exposed raw upstream data")
		}
	}
	type message struct {
		ID          string `json:"uuid"`
		BranchPoint bool   `json:"branch_point"`
		Truncated   bool   `json:"truncated"`
		Text        string `json:"text"`
		Tools       []string
	}
	type history struct {
		Total    int
		Messages []message
	}
	var response struct {
		UUID, Title, Parent string
		History, Branch     history
		Pending             bool `json:"recovery_pending"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil || response.UUID != session.Conversation ||
		response.Parent != session.Parent || response.Title != "Пример ветвления" || !response.Pending || response.History.Total != 5 || response.Branch.Total != 4 ||
		len(response.History.Messages) != 5 || len(response.Branch.Messages) != 4 {
		t.Fatalf("details: %+v, %v", response, err)
	}
	var ids []string
	for _, msg := range response.Branch.Messages {
		ids = append(ids, msg.ID)
	}
	if !slices.Equal(ids, []string{"root", "call", "result", "answer"}) || !response.Branch.Messages[0].BranchPoint ||
		!slices.Equal(response.Branch.Messages[1].Tools, []string{"lookup"}) || !response.Branch.Messages[3].Truncated ||
		len([]rune(response.Branch.Messages[3].Text)) != 4000 {
		t.Fatalf("branch summary: %v", ids)
	}
	missing.Store(true)
	w = settingsRequest(admin, http.MethodGet, path, "", cookie)
	if w.Code != http.StatusNotFound || strings.Contains(w.Body.String(), key) {
		t.Fatalf("missing upstream conversation: HTTP %d %s", w.Code, w.Body)
	}
	if active, err := a.Store.GetSession(ctx, tokenID, session.Protocol, session.SessionID); err != nil || active.Parent != session.Parent || active.PendingJSON != session.PendingJSON {
		t.Fatalf("view changed the binding: %+v, %v", active, err)
	}
}
