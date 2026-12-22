package api

// MCP (Model Context Protocol) endpoint: lets an outside AI client — a desktop assistant, an
// agent framework, a customer's own model — use SmartLDAR's skills with the caller's account.
// JSON-RPC 2.0 over HTTP POST (the "streamable HTTP" transport answering with plain JSON); the
// `smartldar mcp` command bridges stdio clients to it. Authentication is an API token created
// under 我的账号, so every call has the user's permissions and data scope, and drafting skills
// only queue drafts that a person approves.

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/HoneyMeta/SmartLDAR/server/internal/agent"
	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
	"github.com/HoneyMeta/SmartLDAR/server/internal/auth"
)

func init() { register(mcpRoutes) }

var mcpVersions = []string{"2025-06-18", "2025-03-26", "2024-11-05"}

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

func mcpRoutes(s *Server, r chi.Router) {
	if s.G == nil {
		return
	}
	r.Post("/api/mcp", func(w http.ResponseWriter, r *http.Request) {
		var raw json.RawMessage
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20)).Decode(&raw); err != nil {
			writeJSON(w, http.StatusBadRequest, rpcResponse{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcError{-32700, "parse error"}})
			return
		}
		raw = json.RawMessage(strings.TrimSpace(string(raw)))
		if len(raw) > 0 && raw[0] == '[' {
			var reqs []rpcRequest
			if err := json.Unmarshal(raw, &reqs); err != nil {
				writeJSON(w, http.StatusBadRequest, rpcResponse{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcError{-32600, "invalid request"}})
				return
			}
			out := []rpcResponse{}
			for _, q := range reqs {
				if res := s.mcpHandle(r, q); res != nil {
					out = append(out, *res)
				}
			}
			if len(out) == 0 {
				w.WriteHeader(http.StatusAccepted)
				return
			}
			writeJSON(w, http.StatusOK, out)
			return
		}
		var q rpcRequest
		if err := json.Unmarshal(raw, &q); err != nil {
			writeJSON(w, http.StatusBadRequest, rpcResponse{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcError{-32600, "invalid request"}})
			return
		}
		res := s.mcpHandle(r, q)
		if res == nil {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		writeJSON(w, http.StatusOK, res)
	})
	r.Get("/api/mcp", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", "POST")
		writeErr(w, http.StatusMethodNotAllowed, "method", "MCP 端点只接受 POST（不提供 SSE 流）")
	})
}

// mcpHandle answers one JSON-RPC message; nil for a notification.
func (s *Server) mcpHandle(r *http.Request, q rpcRequest) *rpcResponse {
	if len(q.ID) == 0 || string(q.ID) == "null" {
		return nil // notifications (initialized, cancelled, ...) need no answer
	}
	ok := func(v any) *rpcResponse { return &rpcResponse{JSONRPC: "2.0", ID: q.ID, Result: v} }
	fail := func(code int, msg string) *rpcResponse {
		return &rpcResponse{JSONRPC: "2.0", ID: q.ID, Error: &rpcError{code, msg}}
	}
	p := principal(r)
	ctx := r.Context()
	switch q.Method {
	case "initialize":
		var in struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(q.Params, &in)
		ver := mcpVersions[0]
		for _, v := range mcpVersions {
			if v == in.ProtocolVersion {
				ver = v
			}
		}
		return ok(map[string]any{
			"protocolVersion": ver,
			"capabilities":    map[string]any{"tools": map[string]any{"listChanged": false}},
			"serverInfo":      map[string]any{"name": "smartldar", "title": "蜂元智能LDAR", "version": app.Version},
			"instructions": "蜂元智能LDAR（SmartLDAR）的技能：查询台账、检测、维修、排放、法规，以及生成待人工批准的草稿。" +
				"所有调用都以令牌所属用户的权限和数据范围执行；起草类技能只生成草稿，不直接修改记录。多数技能需要 enterprise 参数（企业名称或 ID），可先调用 list_enterprises。",
		})
	case "ping":
		return ok(map[string]any{})
	case "tools/list":
		if !p.Can(auth.PermAIUse) {
			return ok(map[string]any{"tools": []any{}})
		}
		tools := []any{map[string]any{"name": "list_enterprises", "title": "企业列表", "description": "列出当前账号数据范围内的企业（名称和 ID）。",
			"inputSchema": map[string]any{"type": "object", "properties": map[string]any{}}, "annotations": map[string]any{"readOnlyHint": true}}}
		for _, t := range s.G.Tools(ctx, p) {
			schema := map[string]any{}
			for k, v := range t.Params {
				schema[k] = v
			}
			props := map[string]any{"enterprise": map[string]any{"type": "string", "description": "企业名称或 ID；账号只有一家企业时可省略"}}
			if pp, ok := t.Params["properties"].(map[string]any); ok {
				for k, v := range pp {
					props[k] = v
				}
			}
			schema["properties"] = props
			desc := t.Description
			if t.Level == "L1" {
				desc += "（起草类：只生成草稿，须有人在“AI 待批”里逐条批准。）"
			}
			tools = append(tools, map[string]any{"name": t.Name, "title": t.Title, "description": desc, "inputSchema": schema,
				"annotations": map[string]any{"readOnlyHint": t.Level == "L0", "destructiveHint": false, "idempotentHint": t.Level == "L0"}})
		}
		return ok(map[string]any{"tools": tools})
	case "tools/call":
		var in struct {
			Name      string                     `json:"name"`
			Arguments map[string]json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(q.Params, &in); err != nil {
			return fail(-32602, "invalid params")
		}
		text := func(v any, isErr bool) *rpcResponse {
			b, _ := json.MarshalIndent(v, "", " ")
			res := map[string]any{"content": []any{map[string]any{"type": "text", "text": string(b)}}, "isError": isErr}
			if m, isMap := v.(map[string]any); isMap && !isErr {
				res["structuredContent"] = m
			}
			return ok(res)
		}
		if in.Name == "list_enterprises" {
			if !p.Can(auth.PermAIUse) {
				return text(map[string]any{"error": "没有权限"}, true)
			}
			return text(map[string]any{"enterprises": s.G.EnterpriseList(ctx, p)}, false)
		}
		var ent string
		if raw, has := in.Arguments["enterprise"]; has {
			var name string
			_ = json.Unmarshal(raw, &name)
			delete(in.Arguments, "enterprise")
			if strings.TrimSpace(name) != "" {
				id, err := s.G.ResolveEnterprise(ctx, p, name)
				if err != nil {
					return text(map[string]any{"error": mcpErr(err)}, true)
				}
				ent = id
			}
		}
		args, _ := json.Marshal(in.Arguments)
		if in.Arguments == nil {
			args = []byte("{}")
		}
		res, err := s.G.Run(ctx, p, agent.Context{Enterprise: ent}, in.Name, args)
		if errors.Is(err, app.ErrNotFound) && s.G.Tool(ctx, p, in.Name) == nil {
			return fail(-32602, "unknown tool: "+in.Name)
		}
		if err != nil {
			return text(map[string]any{"error": mcpErr(err)}, true)
		}
		out := map[string]any{"data": res.Data}
		if len(res.Links) > 0 {
			out["links"] = res.Links
		}
		return text(out, false)
	}
	return fail(-32601, "method not found: "+q.Method)
}

func mcpErr(err error) string {
	var ue *app.UserError
	switch {
	case errors.As(err, &ue):
		return ue.Msg
	case errors.Is(err, app.ErrForbidden):
		return "没有权限"
	case errors.Is(err, app.ErrNotFound):
		return "没有找到（或不在账号的数据范围内）"
	}
	return "服务器内部错误"
}
