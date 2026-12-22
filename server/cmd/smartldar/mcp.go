package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// mcpProxy bridges an MCP client that speaks stdio (one JSON-RPC message per line) to the
// server's /api/mcp endpoint. It needs no database: only the server URL and an API token
// created under 我的账号 → API 令牌.
//
//	SMARTLDAR_URL=https://ldar.example.com SMARTLDAR_TOKEN=... smartldar mcp
func mcpProxy(args []string) error {
	fs := flag.NewFlagSet("mcp", flag.ExitOnError)
	url := fs.String("url", envOr("SMARTLDAR_URL", "http://127.0.0.1:18650"), "server URL")
	tokenFile := fs.String("token-file", "", "read the API token from this file instead of SMARTLDAR_TOKEN")
	_ = fs.Parse(args)
	token := strings.TrimSpace(os.Getenv("SMARTLDAR_TOKEN"))
	if *tokenFile != "" {
		b, err := os.ReadFile(*tokenFile)
		if err != nil {
			return err
		}
		token = strings.TrimSpace(string(b))
	}
	if token == "" {
		return errors.New("需要 API 令牌：设置 SMARTLDAR_TOKEN 或 -token-file（在“我的账号”里创建）")
	}
	endpoint := strings.TrimRight(*url, "/") + "/api/mcp"
	hc := &http.Client{Timeout: 5 * time.Minute}
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(make([]byte, 1<<20), 8<<20)
	out := bufio.NewWriter(os.Stdout)
	for in.Scan() {
		line := bytes.TrimSpace(in.Bytes())
		if len(line) == 0 {
			continue
		}
		var probe struct {
			ID json.RawMessage `json:"id"`
		}
		_ = json.Unmarshal(line, &probe)
		resp, err := forward(hc, endpoint, token, line)
		if err != nil {
			fmt.Fprintln(os.Stderr, "smartldar mcp:", err)
			if len(probe.ID) > 0 && string(probe.ID) != "null" {
				b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": probe.ID, "error": map[string]any{"code": -32000, "message": err.Error()}})
				resp = b
			}
		}
		if len(resp) > 0 {
			out.Write(bytes.TrimSpace(resp))
			out.WriteByte('\n')
			out.Flush()
		}
	}
	return in.Err()
}

func forward(hc *http.Client, endpoint, token string, body []byte) ([]byte, error) {
	req, err := http.NewRequest("POST", endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(res.Body, 32<<20))
	switch {
	case res.StatusCode == http.StatusAccepted || res.StatusCode == http.StatusNoContent:
		return nil, nil
	case res.StatusCode == http.StatusUnauthorized:
		return nil, errors.New("令牌无效或已过期")
	case res.StatusCode >= 300 && !bytes.Contains(b, []byte(`"jsonrpc"`)):
		return nil, fmt.Errorf("HTTP %d: %s", res.StatusCode, strings.TrimSpace(string(b)))
	}
	return b, nil
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
