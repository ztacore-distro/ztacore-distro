// Copyright The ZTA Core Distro Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string `json:"jsonrpc"`
	ID      any    `json:"id,omitempty"`
	Result  any    `json:"result,omitempty"`
	Error   any    `json:"error,omitempty"`
}

type didOpenParams struct {
	TextDocument struct {
		URI  string `json:"uri"`
		Text string `json:"text"`
	} `json:"textDocument"`
}

type didChangeParams struct {
	TextDocument struct {
		URI string `json:"uri"`
	} `json:"textDocument"`
	ContentChanges []struct {
		Text string `json:"text"`
	} `json:"contentChanges"`
}

type diagnostic struct {
	Range    struct {
		Start struct{ Line, Character int } `json:"start"`
		End   struct{ Line, Character int } `json:"end"`
	} `json:"range"`
	Severity int    `json:"severity"`
	Message  string `json:"message"`
}

type publishParams struct {
	URI         string       `json:"uri"`
	Diagnostics []diagnostic `json:"diagnostics"`
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	writer := os.Stdout
	for {
		req, err := readMessage(reader)
		if err != nil {
			if err == io.EOF {
				return
			}
			fmt.Fprintln(os.Stderr, "read error:", err)
			return
		}
		handle(req, writer)
	}
}

func readMessage(r *bufio.Reader) (rpcRequest, error) {
	var req rpcRequest
	// read headers
	contentLength := 0
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return req, err
		}
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			break
		}
		if strings.HasPrefix(strings.ToLower(line), "content-length:") {
			fmt.Sscanf(line, "Content-Length: %d", &contentLength)
		}
	}
	if contentLength == 0 {
		// try reading a single JSON line (fallback)
		b, err := r.ReadBytes('\n')
		if err != nil && len(b) == 0 {
			return req, err
		}
		if err := json.Unmarshal(b, &req); err != nil {
			return req, err
		}
		return req, nil
	}
	buf := make([]byte, contentLength)
	if _, err := io.ReadFull(r, buf); err != nil {
		return req, err
	}
	if err := json.Unmarshal(buf, &req); err != nil {
		return req, err
	}
	return req, nil
}

func writeMessage(w io.Writer, v any) {
	data, _ := json.Marshal(v)
	fmt.Fprintf(w, "Content-Length: %d\r\n\r\n%s", len(data), data)
}

func handle(req rpcRequest, w io.Writer) {
	switch req.Method {
	case "initialize":
		writeMessage(w, rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"capabilities": map[string]any{
					"textDocumentSync": 1,
				},
				"serverInfo": map[string]any{"name": "cedar-lsp", "version": "0.1.0"},
			},
		})
	case "initialized":
		// no-op
	case "shutdown":
		writeMessage(w, rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: nil})
	case "exit":
		os.Exit(0)
	case "textDocument/didOpen":
		var p didOpenParams
		_ = json.Unmarshal(req.Params, &p)
		publish(w, p.TextDocument.URI, p.TextDocument.Text)
	case "textDocument/didChange":
		var p didChangeParams
		_ = json.Unmarshal(req.Params, &p)
		if len(p.ContentChanges) > 0 {
			publish(w, p.TextDocument.URI, p.ContentChanges[len(p.ContentChanges)-1].Text)
		}
	default:
		if req.ID != nil {
			writeMessage(w, rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: nil})
		}
	}
}

func publish(w io.Writer, uri, text string) {
	diags := analyze(text)
	writeMessage(w, map[string]any{
		"jsonrpc": "2.0",
		"method":  "textDocument/publishDiagnostics",
		"params":  publishParams{URI: uri, Diagnostics: diags},
	})
}

// Analyze is exported for testing.
func Analyze(text string) []diagnostic {
	return analyze(text)
}

func analyze(text string) []diagnostic {
	var diags []diagnostic
	lines := strings.Split(text, "\n")
	// brace balance
	depth := 0
	for i, line := range lines {
		for _, c := range line {
			switch c {
			case '{':
				depth++
			case '}':
				depth--
				if depth < 0 {
					d := diagnostic{Severity: 1, Message: "unexpected closing brace"}
					d.Range.Start.Line = i
					d.Range.End.Line = i
					d.Range.End.Character = len(line)
					diags = append(diags, d)
					depth = 0
				}
			}
		}
	}
	if depth != 0 {
		last := len(lines) - 1
		d := diagnostic{Severity: 1, Message: "unclosed brace"}
		d.Range.Start.Line = last
		d.Range.End.Line = last
		d.Range.End.Character = len(lines[last])
		diags = append(diags, d)
	}
	// keyword check: at least one permit/forbid
	if !strings.Contains(text, "permit") && !strings.Contains(text, "forbid") {
		d := diagnostic{Severity: 2, Message: "policy should contain permit or forbid"}
		d.Range.Start.Line = 0
		d.Range.End.Line = 0
		d.Range.End.Character = 0
		diags = append(diags, d)
	}
	return diags
}
