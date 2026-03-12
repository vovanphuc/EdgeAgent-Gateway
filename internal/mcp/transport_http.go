package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"github.com/edgeagent/gateway/internal/safety"
)

// HTTPTransport serves MCP over Streamable HTTP.
type HTTPTransport struct {
	server   *Server
	auth     safety.AuthProvider
	addr     string
	httpServ *http.Server
}

// NewHTTPTransport creates a new HTTP transport.
func NewHTTPTransport(server *Server, auth safety.AuthProvider, addr string) *HTTPTransport {
	return &HTTPTransport{
		server: server,
		auth:   auth,
		addr:   addr,
	}
}

// Serve starts the HTTP server.
func (t *HTTPTransport) Serve(ctx context.Context) error {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /mcp", t.handleMCP)
	mux.HandleFunc("GET /health", t.handleHealth)

	// REST-style API endpoints for dashboard
	mux.HandleFunc("GET /devices", t.handleListDevices)
	mux.HandleFunc("GET /devices/{id}", t.handleGetDevice)
	mux.HandleFunc("GET /approvals", t.handleListApprovals)
	mux.HandleFunc("POST /approvals/{id}/resolve", t.handleResolveApproval)

	t.httpServ = &http.Server{
		Addr:    t.addr,
		Handler: mux,
	}

	slog.Info("HTTP transport starting", "addr", t.addr)

	go func() {
		<-ctx.Done()
		t.httpServ.Shutdown(context.Background())
	}()

	if err := t.httpServ.ListenAndServe(); err != http.ErrServerClosed {
		return err
	}
	return nil
}

func (t *HTTPTransport) handleMCP(w http.ResponseWriter, r *http.Request) {
	// Authenticate
	token := r.Header.Get("Authorization")
	if len(token) > 7 && token[:7] == "Bearer " {
		token = token[7:]
	}

	caller, err := t.auth.Validate(r.Context(), token)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	var req jsonRPCRequest
	if err := json.Unmarshal(body, &req); err != nil {
		writeJSONError(w, nil, -32700, "Parse error")
		return
	}

	switch req.Method {
	case "tools/call":
		var params struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		json.Unmarshal(req.Params, &params)

		resp, err := t.server.HandleToolCall(r.Context(), caller, ToolCallRequest{
			Name:      params.Name,
			Arguments: params.Arguments,
		})
		if err != nil {
			writeJSONResult(w, req.ID, map[string]interface{}{
				"content": []map[string]string{{"type": "text", "text": err.Error()}},
				"isError": true,
			})
			return
		}
		writeJSONResult(w, req.ID, resp)

	case "tools/list":
		tools := t.server.ListTools()
		writeJSONResult(w, req.ID, map[string]interface{}{"tools": tools})

	default:
		writeJSONError(w, req.ID, -32601, fmt.Sprintf("Method not found: %s", req.Method))
	}
}

func (t *HTTPTransport) handleHealth(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "healthy",
		"devices": t.server.registry.DeviceCount(),
	})
}

func (t *HTTPTransport) handleListDevices(w http.ResponseWriter, r *http.Request) {
	devices := t.server.registry.List("", "")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(devices)
}

func (t *HTTPTransport) handleGetDevice(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	dev, err := t.server.registry.Get(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(dev)
}

func (t *HTTPTransport) handleListApprovals(w http.ResponseWriter, r *http.Request) {
	pending := t.server.approval.ListPending()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(pending)
}

func (t *HTTPTransport) handleResolveApproval(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var body struct {
		Decision string `json:"decision"`
		Reason   string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	// TODO: extract approver from auth
	if err := t.server.approval.Resolve(id, body.Decision, "http-user", body.Reason); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func writeJSONResult(w http.ResponseWriter, id *json.RawMessage, result interface{}) {
	resp := jsonRPCResponse{JSONRPC: "2.0", ID: id, Result: result}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func writeJSONError(w http.ResponseWriter, id *json.RawMessage, code int, message string) {
	resp := jsonRPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Error:   &jsonRPCError{Code: code, Message: message},
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
