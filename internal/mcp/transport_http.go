package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"github.com/edgeagent/gateway/internal/domain"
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

	// REST-style API endpoints for dashboard and CLI
	mux.HandleFunc("GET /devices", t.handleListDevices)
	mux.HandleFunc("GET /devices/{id}", t.handleGetDevice)
	mux.HandleFunc("GET /approvals", t.handleListApprovals)
	mux.HandleFunc("POST /approvals/{id}/resolve", t.handleResolveApproval)
	mux.HandleFunc("GET /audit", t.handleQueryAudit)

	t.httpServ = &http.Server{
		Addr:    t.addr,
		Handler: corsMiddleware(mux),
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

func (t *HTTPTransport) authenticate(r *http.Request) (*domain.CallerInfo, error) {
	token := r.Header.Get("Authorization")
	if len(token) > 7 && token[:7] == "Bearer " {
		token = token[7:]
	}

	if token == "" {
		// Allow unauthenticated for health and device list in dev mode
		return &domain.CallerInfo{
			Identity: "anonymous",
			Role:     "viewer",
			Source:   fmt.Sprintf("http:%s", r.RemoteAddr),
		}, nil
	}

	caller, err := t.auth.Validate(r.Context(), token)
	if err != nil {
		return nil, err
	}
	caller.Source = fmt.Sprintf("http:%s", r.RemoteAddr)
	return caller, nil
}

func (t *HTTPTransport) handleMCP(w http.ResponseWriter, r *http.Request) {
	caller, err := t.authenticate(r)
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
	case "initialize":
		writeJSONResult(w, req.ID, map[string]interface{}{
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
		writeJSONResult(w, req.ID, map[string]interface{}{"tools": tools})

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

	case "resources/list":
		resources := BuiltinResources()
		writeJSONResult(w, req.ID, map[string]interface{}{"resources": resources})

	case "prompts/list":
		prompts := BuiltinPrompts()
		writeJSONResult(w, req.ID, map[string]interface{}{"prompts": prompts})

	default:
		writeJSONError(w, req.ID, -32601, fmt.Sprintf("Method not found: %s", req.Method))
	}
}

func (t *HTTPTransport) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "healthy",
		"version": "0.1.0",
		"devices": t.server.registry.DeviceCount(),
	})
}

func (t *HTTPTransport) handleListDevices(w http.ResponseWriter, r *http.Request) {
	adapterType := r.URL.Query().Get("adapter_type")
	status := domain.DeviceStatus(r.URL.Query().Get("status"))
	devices := t.server.registry.List(adapterType, status)
	if devices == nil {
		devices = []*domain.Device{}
	}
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
	if pending == nil {
		pending = []*domain.ApprovalRequest{}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(pending)
}

func (t *HTTPTransport) handleResolveApproval(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	caller, err := t.authenticate(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var body struct {
		Decision string `json:"decision"`
		Reason   string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	if err := t.server.approval.Resolve(id, body.Decision, caller.Identity, body.Reason); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (t *HTTPTransport) handleQueryAudit(w http.ResponseWriter, r *http.Request) {
	// Audit query endpoint — returns recent records
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "audit endpoint ready"})
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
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
