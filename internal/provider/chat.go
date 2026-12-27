// Package provider speaks the text-only subset of OpenAI Chat Completions.
package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/zhangfanhang/fan-api/internal/config"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}
type Request struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	MaxTokens   int64     `json:"max_completion_tokens,omitempty"`
	LegacyMax   int64     `json:"max_tokens,omitempty"`
	Stream      bool      `json:"stream"`
	Temperature *float64  `json:"temperature,omitempty"`
}
type Usage struct {
	Input  int64 `json:"prompt_tokens"`
	Output int64 `json:"completion_tokens"`
	Total  int64 `json:"total_tokens"`
}
type Choice struct {
	Index   int     `json:"index"`
	Message Message `json:"message"`
	Finish  string  `json:"finish_reason"`
}
type Response struct {
	ID      string   `json:"id"`
	Object  string   `json:"object"`
	Created int64    `json:"created"`
	Model   string   `json:"model"`
	Choices []Choice `json:"choices"`
	Usage   Usage    `json:"usage"`
}

// Validate also sets a bounded output default. Keep max_tokens for older servers.
func (r *Request) Validate() bool {
	if r.Model == "" || r.Stream || len(r.Messages) == 0 || len(r.Messages) > 128 {
		return false
	}
	if r.Temperature != nil && (*r.Temperature < 0 || *r.Temperature > 2) {
		return false
	}
	for _, m := range r.Messages {
		if (m.Role != "user" && m.Role != "assistant" && m.Role != "system") || strings.TrimSpace(m.Content) == "" {
			return false
		}
	}
	if r.MaxTokens < 0 || r.LegacyMax < 0 || (r.MaxTokens != 0 && r.LegacyMax != 0) {
		return false
	}
	if r.MaxTokens == 0 && r.LegacyMax == 0 {
		r.MaxTokens = 512
	}
	return r.MaxTokens <= 8192 && r.LegacyMax <= 8192
}

// Input tokenization varies by model. Reserve conservatively until usage arrives.
func (r Request) Reserve(m config.Model) int64 {
	input := int64(16)
	for _, msg := range r.Messages {
		input += int64(len(msg.Content)) + 16
	}
	in, out := m.Rates()
	return input*in + (r.MaxTokens+r.LegacyMax)*out
}

var ErrUpstream = errors.New("upstream_error")
var ErrUsage = errors.New("invalid_usage")
var client = &http.Client{Timeout: 45 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func Chat(ctx context.Context, m config.Model, r Request) (Response, error) {
	if m.Alias == "demo" {
		return echo(r), nil
	}
	r.Model = m.Model
	data, err := json.Marshal(r)
	if err != nil {
		return Response{}, ErrUpstream
	}
	req, err := http.NewRequestWithContext(ctx, "POST", strings.TrimRight(m.BaseURL, "/")+"/chat/completions", bytes.NewReader(data))
	if err != nil {
		return Response{}, ErrUpstream
	}
	req.Header.Set("Authorization", "Bearer "+m.Secret)
	req.Header.Set("Content-Type", "application/json")
	res, err := client.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return Response{}, context.DeadlineExceeded
		}
		return Response{}, ErrUpstream
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return Response{}, ErrUpstream
	}
	var reply Response
	// A missing completion_tokens field must not silently become a free output.
	var wire struct {
		*Response
		Usage struct {
			Input  int64  `json:"prompt_tokens"`
			Output *int64 `json:"completion_tokens"`
			Total  int64  `json:"total_tokens"`
		} `json:"usage"`
	}
	wire.Response = &reply
	raw, err := io.ReadAll(io.LimitReader(res.Body, (4<<20)+1))
	if errors.Is(err, context.DeadlineExceeded) {
		return Response{}, context.DeadlineExceeded
	}
	if err != nil || len(raw) > 4<<20 || json.Unmarshal(raw, &wire) != nil || len(reply.Choices) != 1 || reply.Choices[0].Message.Role != "assistant" {
		return Response{}, ErrUpstream
	}
	if wire.Usage.Output == nil {
		return Response{}, ErrUsage
	}
	reply.Usage = Usage{Input: wire.Usage.Input, Output: *wire.Usage.Output, Total: wire.Usage.Total}
	u := reply.Usage
	in, out := m.Rates()
	if u.Input <= 0 || u.Input > 10000000 || u.Output < 0 || u.Output > r.MaxTokens+r.LegacyMax || u.Total != u.Input+u.Output ||
		u.Input*in+u.Output*out > r.Reserve(m) {
		return Response{}, ErrUsage
	}
	reply.Model = m.Alias
	return reply, nil
}

// Local deterministic accounting: one Unicode code point per simulated token.
func echo(r Request) Response {
	var u Usage
	for _, msg := range r.Messages {
		u.Input += int64(utf8.RuneCountInString(msg.Content))
	}
	text := []rune("Echo · " + r.Messages[len(r.Messages)-1].Content)
	reason := "stop"
	if n := r.MaxTokens + r.LegacyMax; int64(len(text)) > n {
		text = text[:n]
		reason = "length"
	}
	u.Output = int64(len(text))
	u.Total = u.Input + u.Output
	return Response{Model: r.Model, Created: time.Now().Unix(), Object: "chat.completion", Choices: []Choice{{Message: Message{"assistant", string(text)}, Finish: reason}}, Usage: u}
}
