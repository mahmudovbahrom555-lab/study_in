package openai

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"

	goopenai "github.com/sashabaranov/go-openai"
)

// Новые модели (gpt-6) отвергают max_tokens и любую temperature, кроме 1 —
// проверено запросами к API 2026-12-20.
func TestChat_RequestWorksForNewModels(t *testing.T) {
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&body)
		_, _ = w.Write([]byte(`{"model":"gpt-6-luna","choices":[{"message":{"content":"{}"}}],"usage":{"prompt_tokens":3,"completion_tokens":5}}`))
	}))
	defer srv.Close()
	cfg := goopenai.DefaultConfig("k")
	cfg.BaseURL = srv.URL
	c := &Client{c: goopenai.NewClientWithConfig(cfg), apiKey: "k", model: ModelGPT6Luna}

	resp, err := c.Chat(context.Background(), ChatRequest{MaxTokens: 1250, JSONMode: true})
	if err != nil {
		t.Fatal(err)
	}
	if body["max_completion_tokens"] != float64(1250) {
		t.Errorf("max_completion_tokens = %v", body["max_completion_tokens"])
	}
	for _, k := range []string{"max_tokens", "temperature"} {
		if _, ok := body[k]; ok {
			t.Errorf("%s is sent: %v", k, body[k])
		}
	}
	if resp.TokensIn != 3 || resp.TokensOut != 5 {
		t.Errorf("usage: %+v", resp)
	}
}

func TestCalcCostUSD_DatedModelName(t *testing.T) {
	got := CalcCostUSD("gpt-4o-mini-2024-07-18", 1_000_000, 1_000_000)
	if math.Abs(got-0.75) > 1e-9 {
		t.Fatalf("a dated name costs like its model: %v", got)
	}
	if CalcCostUSD("unknown-model", 1000, 1000) != 0 {
		t.Fatal("unknown model")
	}
}
