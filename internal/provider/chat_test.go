package provider

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/zhangfanhang/fan-api/internal/config"
)

func TestDemo(t *testing.T) {
	r := Request{Model: "demo", Messages: []Message{{"user", "你好"}}}
	if !r.Validate() || r.MaxTokens != 512 {
		t.Fatal("missing default")
	}
	res := echo(r)
	if res.Usage.Input != 2 || res.Usage.Output != 9 || res.Usage.Total != 11 {
		t.Fatal(res.Usage)
	}
	r.MaxTokens = 1
	if echo(r).Choices[0].Finish != "length" {
		t.Fatal("missing output limit")
	}
	r.LegacyMax = 4
	if r.Validate() {
		t.Fatal("accepted conflicting limits")
	}
}

func TestInvalidUsageAndTimeout(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":"unmetered"}}]}`)
	}))
	defer up.Close()
	m := config.Model{Alias: "test", BaseURL: up.URL}
	if _, err := Chat(context.Background(), m, Request{}); err != ErrUsage {
		t.Fatal(err)
	}
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	if _, err := Chat(ctx, m, Request{}); err != context.DeadlineExceeded {
		t.Fatal(err)
	}
}

func TestUsageBounds(t *testing.T) {
	for _, usage := range []string{
		`{"prompt_tokens":10,"total_tokens":10}`,
		`{"prompt_tokens":10,"completion_tokens":2,"total_tokens":11}`,
		`{"prompt_tokens":999,"completion_tokens":2,"total_tokens":1001}`,
		`{"prompt_tokens":1,"completion_tokens":10,"total_tokens":11}`,
	} {
		up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":"OK"}}],"usage":`+usage+`}`)
		}))
		m := config.Model{Alias: "test", BaseURL: up.URL, InputUSD: 1, OutputUSD: 1}
		_, err := Chat(context.Background(), m, Request{MaxTokens: 4})
		up.Close()
		if err != ErrUsage {
			t.Fatal("accepted invalid usage", usage, err)
		}
	}
}
