package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"

	"github.com/edgeagent/gateway/internal/domain"
	"github.com/edgeagent/gateway/internal/safety"
)

// StdioTransport handles MCP communication over stdin/stdout.
type StdioTransport struct {
	server      *Server
	reader      *bufio.Reader
	writer      io.Writer
	defaultRole string
}

// NewStdioTransport creates a new stdio transport.
func NewStdioTransport(server *Server, reader io.Reader, writer io.Writer, defaultRole string) *StdioTransport {
	return &StdioTransport{
		server:      server,
		reader:      bufio.NewReaderSize(reader, 1024*1024),
		writer:      writer,
		defaultRole: defaultRole,
	}
}

// Serve reads JSON-RPC messages from stdin and writes responses to stdout.
func (t *StdioTransport) Serve(ctx context.Context) error {
	caller := safety.StdioAuth(t.defaultRole)
	scanner := bufio.NewScanner(t.reader)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)

	slog.Info("stdio transport ready", "role", caller.Role)

	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		var req jsonRPCRequest
		if err := json.Unmarshal(line, &req); err != nil {
			t.writeError(nil, -32700, "Parse error", nil)
			continue
		}

		t.handleRequest(ctx, caller, &req)
	}

	return scanner.Err()
}

type jsonRPCRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      *json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type jsonRPCResponse struct {
	JSONRPC string           `json:"jsonrpc"`
	ID      *json.RawMessage `json:"id,omitempty"`
	Result  interface{}      `json:"result,omitempty"`
	Error   *jsonRPCError    `json:"error,omitempty"`
}

type jsonRPCError struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func (t *StdioTransport) handleRequest(ctx context.Context, caller *domain.CallerInfo, req *jsonRPCRequest) {
	switch req.Method {
	case "initialize":
		t.writeResult(req.ID, map[string]interface{}{
			"protocolVersion": "2025-03-26",
			"capabilities": map[string]interface{}{
				"tools":     map[string]interface{}{"listChanged": true},
				"resources": map[string]interface{}{"listChanged": true},
				"prompts":   map[string]interface{}{"listChanged": false},
			},
			"serverInfo": map[string]interface{}{
				"name":    "edgeagent-gateway",
				"version": "0.1.0",
			},
		})

	case "tools/list":
		tools := t.server.ListTools()
		t.writeResult(req.ID, map[string]interface{}{"tools": tools})

	case "tools/call":
		var params struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		json.Unmarshal(req.Params, &params)

		resp, err := t.server.HandleToolCall(ctx, caller, ToolCallRequest{
			Name:      params.Name,
			Arguments: params.Arguments,
		})
		if err != nil {
			t.writeResult(req.ID, map[string]interface{}{
				"content": []map[string]string{{"type": "text", "text": err.Error()}},
				"isError": true,
			})
			return
		}
		t.writeResult(req.ID, resp)

	case "resources/list":
		t.writeResult(req.ID, map[string]interface{}{"resources": []interface{}{}})

	case "prompts/list":
		t.writeResult(req.ID, map[string]interface{}{"prompts": []interface{}{}})

	default:
		t.writeError(req.ID, -32601, fmt.Sprintf("Method not found: %s", req.Method), nil)
	}
}

func (t *StdioTransport) writeResult(id *json.RawMessage, result interface{}) {
	resp := jsonRPCResponse{JSONRPC: "2.0", ID: id, Result: result}
	data, _ := json.Marshal(resp)
	fmt.Fprintf(t.writer, "%s\n", data)
}

func (t *StdioTransport) writeError(id *json.RawMessage, code int, message string, data interface{}) {
	resp := jsonRPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Error:   &jsonRPCError{Code: code, Message: message, Data: data},
	}
	out, _ := json.Marshal(resp)
	fmt.Fprintf(t.writer, "%s\n", out)
}
