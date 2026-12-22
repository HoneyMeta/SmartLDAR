// Package ai is the single exit for all model calls. It speaks the OpenAI-compatible chat
// completions protocol, so a cloud relay, a domestic model API or a self-hosted Qwen behind
// vLLM, Ollama or llama.cpp are interchangeable by configuration. It enforces the on/off
// switch and the monthly token budget, writes every call to the usage ledger, and can replay
// recorded answers for demos without using tokens.
//
// Nothing in this package may produce detection values, detection times, detectors,
// instrument ids or calibration data; callers only use model output as drafts for a person.
package ai

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/HoneyMeta/SmartLDAR/server/internal/config"
)

// Errors.
var (
	ErrDisabled = errors.New("AI 功能未启用")
	ErrBudget   = errors.New("本月 AI 用量已达预算上限")
)

// Part is one piece of multimodal content.
type Part struct {
	Type     string    `json:"type"`
	Text     string    `json:"text,omitempty"`
	ImageURL *ImageURL `json:"image_url,omitempty"`
}

// ImageURL holds an image as a data URL.
type ImageURL struct {
	URL    string `json:"url"`
	Detail string `json:"detail,omitempty"`
}

// Message is a chat message; Content is a string or []Part. An assistant message that calls
// tools carries ToolCalls; the answer to a call is a "tool" message with ToolCallID.
type Message struct {
	Role       string     `json:"role"`
	Content    any        `json:"content"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
}

// Tool is a function the model may call (OpenAI "tools" format).
type Tool struct {
	Type     string       `json:"type"` // "function"
	Function ToolFunction `json:"function"`
}

// ToolFunction describes a callable function; Parameters is a JSON schema.
type ToolFunction struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
}

// ToolCall is a call requested by the model; Arguments is a JSON string.
type ToolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

// TextPart returns a text part.
func TextPart(s string) Part { return Part{Type: "text", Text: s} }

// ImagePart returns an image part from raw bytes.
func ImagePart(mime string, data []byte) Part {
	return Part{Type: "image_url", ImageURL: &ImageURL{URL: "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data), Detail: "high"}}
}

// Request is a model call.
type Request struct {
	Feature     string
	UserID      string
	Vision      bool
	Messages    []Message
	MaxTokens   int
	Temperature *float64
	JSON        bool
	Tools       []Tool
}

// Response is the model answer.
type Response struct {
	Text             string     `json:"text"`
	Model            string     `json:"model"`
	PromptTokens     int        `json:"prompt_tokens"`
	CompletionTokens int        `json:"completion_tokens"`
	Replay           bool       `json:"replay"`
	LatencyMS        int        `json:"latency_ms"`
	ToolCalls        []ToolCall `json:"tool_calls,omitempty"`
}

// Gateway is the model exit.
type Gateway struct {
	cfg    config.AIConfig
	db     *pgxpool.Pool
	client *http.Client
	// Record, when set, saves every answer for later replay.
	Record bool
}

// New returns a gateway.
func New(cfg config.AIConfig, db *pgxpool.Pool) *Gateway {
	return &Gateway{cfg: cfg, db: db, client: &http.Client{Timeout: cfg.Timeout}}
}

// Enabled reports whether calls are allowed (configured and switched on, or replay available).
func (g *Gateway) Enabled() bool {
	return g != nil && (g.cfg.Enabled || g.cfg.ReplayDir != "")
}

// Info describes the configuration without secrets.
func (g *Gateway) Info() map[string]any {
	host := ""
	if g.cfg.BaseURL != "" {
		host = g.cfg.BaseURL
		if i := strings.Index(host, "://"); i >= 0 {
			host = host[i+3:]
		}
		if i := strings.Index(host, "/"); i >= 0 {
			host = host[:i]
		}
	}
	return map[string]any{"enabled": g.Enabled(), "endpoint_host": host, "model": g.cfg.Model, "vision_model": g.cfg.VisionModel,
		"monthly_tokens": g.cfg.MonthlyTokens, "replay": g.cfg.ReplayDir != ""}
}

func (g *Gateway) key(req Request, model string) string {
	h := sha256.New()
	fmt.Fprint(h, req.Feature, "\n", model, "\n")
	_ = json.NewEncoder(h).Encode(req.Messages)
	if len(req.Tools) > 0 {
		_ = json.NewEncoder(h).Encode(req.Tools)
	}
	return hex.EncodeToString(h.Sum(nil))[:32]
}

// UsedThisMonth returns the tokens used in the current month.
func (g *Gateway) UsedThisMonth(ctx context.Context) (int64, error) {
	var n int64
	err := g.db.QueryRow(ctx, `SELECT coalesce(sum(prompt_tokens + completion_tokens), 0) FROM ai_usage
		WHERE NOT replay AND at >= date_trunc('month', now())`).Scan(&n)
	return n, err
}

// Chat calls the model.
func (g *Gateway) Chat(ctx context.Context, req Request) (*Response, error) {
	if g == nil {
		return nil, ErrDisabled
	}
	model := g.cfg.Model
	if req.Vision {
		model = g.cfg.VisionModel
	}
	key := g.key(req, model)
	if g.cfg.ReplayDir != "" {
		if b, err := os.ReadFile(filepath.Join(g.cfg.ReplayDir, req.Feature, key+".json")); err == nil {
			var r Response
			if json.Unmarshal(b, &r) == nil {
				r.Replay = true
				g.ledger(ctx, req, &r, nil)
				return &r, nil
			}
		}
	}
	if !g.cfg.Enabled {
		return nil, ErrDisabled
	}
	if g.cfg.MonthlyTokens > 0 {
		used, err := g.UsedThisMonth(ctx)
		if err == nil && used >= g.cfg.MonthlyTokens {
			return nil, ErrBudget
		}
	}
	body := map[string]any{"model": model, "messages": req.Messages}
	if req.MaxTokens > 0 {
		body["max_tokens"] = req.MaxTokens
	}
	if req.Temperature != nil {
		body["temperature"] = *req.Temperature
	}
	if req.JSON {
		body["response_format"] = map[string]string{"type": "json_object"}
	}
	if len(req.Tools) > 0 {
		body["tools"] = req.Tools
		body["tool_choice"] = "auto"
	}
	b, _ := json.Marshal(body)
	start := time.Now()
	hreq, err := http.NewRequestWithContext(ctx, http.MethodPost, g.cfg.BaseURL+"/chat/completions", bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	hreq.Header.Set("Content-Type", "application/json")
	if g.cfg.APIKey != "" {
		hreq.Header.Set("Authorization", "Bearer "+g.cfg.APIKey)
	}
	resp, err := g.client.Do(hreq)
	if err != nil {
		g.ledger(ctx, req, &Response{Model: model, LatencyMS: int(time.Since(start).Milliseconds())}, err)
		return nil, fmt.Errorf("模型服务不可达：%w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if resp.StatusCode/100 != 2 {
		// Some local servers reject response_format; retry once without it.
		if req.JSON && resp.StatusCode == http.StatusBadRequest {
			req.JSON = false
			return g.Chat(ctx, req)
		}
		e := fmt.Errorf("模型服务返回 %d：%s", resp.StatusCode, truncate(string(raw), 300))
		g.ledger(ctx, req, &Response{Model: model, LatencyMS: int(time.Since(start).Milliseconds())}, e)
		return nil, e
	}
	var out struct {
		Model   string `json:"model"`
		Choices []struct {
			Message struct {
				Content   any        `json:"content"`
				ToolCalls []ToolCall `json:"tool_calls"`
			} `json:"message"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || len(out.Choices) == 0 {
		e := fmt.Errorf("模型返回格式无法解析")
		g.ledger(ctx, req, &Response{Model: model}, e)
		return nil, e
	}
	r := &Response{Model: model, PromptTokens: out.Usage.PromptTokens, CompletionTokens: out.Usage.CompletionTokens, LatencyMS: int(time.Since(start).Milliseconds()),
		ToolCalls: out.Choices[0].Message.ToolCalls}
	switch c := out.Choices[0].Message.Content.(type) {
	case string:
		r.Text = c
	case []any:
		for _, p := range c {
			if m, ok := p.(map[string]any); ok {
				if t, ok := m["text"].(string); ok {
					r.Text += t
				}
			}
		}
	}
	g.ledger(ctx, req, r, nil)
	if g.Record && g.cfg.ReplayDir != "" {
		dir := filepath.Join(g.cfg.ReplayDir, req.Feature)
		_ = os.MkdirAll(dir, 0o755)
		if b, err := json.MarshalIndent(r, "", "  "); err == nil {
			_ = os.WriteFile(filepath.Join(dir, key+".json"), b, 0o644)
		}
	}
	return r, nil
}

func (g *Gateway) ledger(ctx context.Context, req Request, r *Response, callErr error) {
	if g.db == nil {
		return
	}
	var uid any
	if req.UserID != "" {
		uid = req.UserID
	}
	msg := ""
	if callErr != nil {
		msg = truncate(callErr.Error(), 500)
	}
	_, _ = g.db.Exec(context.WithoutCancel(ctx), `INSERT INTO ai_usage(user_id, feature, model, prompt_tokens, completion_tokens, latency_ms, ok, replay, error)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`, uid, req.Feature, r.Model, r.PromptTokens, r.CompletionTokens, r.LatencyMS, callErr == nil, r.Replay, msg)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

// ExtractJSON returns the first JSON object or array in a model answer (models sometimes wrap
// JSON in prose or code fences).
func ExtractJSON(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```") {
		s = strings.TrimPrefix(s, "```json")
		s = strings.TrimPrefix(s, "```")
		if i := strings.LastIndex(s, "```"); i >= 0 {
			s = s[:i]
		}
		s = strings.TrimSpace(s)
	}
	start := strings.IndexAny(s, "{[")
	if start < 0 {
		return s
	}
	open, close := s[start], byte('}')
	if open == '[' {
		close = ']'
	}
	depth, inStr, esc := 0, false, false
	for i := start; i < len(s); i++ {
		c := s[i]
		switch {
		case esc:
			esc = false
		case c == '\\' && inStr:
			esc = true
		case c == '"':
			inStr = !inStr
		case inStr:
		case c == open:
			depth++
		case c == close:
			depth--
			if depth == 0 {
				return s[start : i+1]
			}
		}
	}
	return s[start:]
}
