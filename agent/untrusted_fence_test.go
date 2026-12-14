package agent

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Autumn-27/norma/llm"
)

// The fence must land on the Venice (OpenAI-format) wire, not only Bedrock.
func TestUntrustedFenceVeniceDispatch(t *testing.T) {
	t.Setenv("ARTEX_UNTRUSTED_BOUNDARY", "1")
	var body string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		body = string(raw)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"x","object":"chat.completion","choices":[{"index":0,"message":{"role":"assistant","content":"OK"},"finish_reason":"stop"}],"usage":{"prompt_tokens":1,"completion_tokens":1}}`))
	}))
	defer server.Close()

	p, err := ConfigFrom("openai", "m", server.URL, "k", "").NewProvider()
	if err != nil {
		t.Fatal(err)
	}
	req := llm.CompletionRequest{
		System: []string{"sys"},
		Messages: []llm.Message{
			{Role: llm.RoleAssistant, Content: []llm.ContentBlock{{Type: llm.BlockToolUse, ID: "t1", Name: "probe", Input: json.RawMessage(`{}`)}}},
			{Role: llm.RoleUser, Content: []llm.ContentBlock{llm.ToolResultText("t1", "HTTP/1.1 200 OK\nbody", false)}},
		},
	}
	if _, _, _, err := p.Complete(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(body, untrustedIntro); n != 1 {
		t.Fatalf("frame count = %d, want 1\n%s", n, body)
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(body), &parsed); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(body, untrustedNoteMarker) {
		t.Fatalf("system note missing from venice body\n%s", body)
	}
}

// On the Bedrock path the fence appears exactly once, not once per layer.
func TestUntrustedFenceBedrockExactlyOnce(t *testing.T) {
	t.Setenv("ARTEX_UNTRUSTED_BOUNDARY", "1")
	var body string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		body = string(raw)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"type":"message","content":[{"type":"text","text":"done"}],"stop_reason":"end_turn","usage":{"input_tokens":1,"output_tokens":1}}`))
	}))
	defer server.Close()

	p, err := ConfigFrom("bedrock-gateway", "test.model", server.URL+"/bedrock", "tok", "").NewProvider()
	if err != nil {
		t.Fatal(err)
	}
	req := llm.CompletionRequest{
		System: []string{"sys"},
		Messages: []llm.Message{
			{Role: llm.RoleAssistant, Content: []llm.ContentBlock{{Type: llm.BlockToolUse, ID: "t1", Name: "probe", Input: json.RawMessage(`{}`)}}},
			{Role: llm.RoleUser, Content: []llm.ContentBlock{llm.ToolResultText("t1", "HTTP/1.1 200 OK\nbody", false)}},
		},
	}
	if _, _, _, err := p.Complete(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(body, untrustedIntro); n != 1 {
		t.Fatalf("frame count = %d, want exactly 1\n%s", n, body)
	}
	if !strings.Contains(body, untrustedNoteMarker) {
		t.Fatalf("system note missing from bedrock body\n%s", body)
	}
}
