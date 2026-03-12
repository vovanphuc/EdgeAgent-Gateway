package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
)

// Template for writing a new Go adapter for EdgeAgent Gateway.
// Copy this directory and implement the handler functions.

type Request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      *int            `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type Response struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      *int        `json:"id,omitempty"`
	Result  interface{} `json:"result,omitempty"`
	Error   *RPCError   `json:"error,omitempty"`
}

type RPCError struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)

	for scanner.Scan() {
		var req Request
		if err := json.Unmarshal(scanner.Bytes(), &req); err != nil {
			sendError(nil, -32700, "Parse error", nil)
			continue
		}

		switch req.Method {
		case "initialize":
			handleInitialize(req)
		case "discover":
			handleDiscover(req)
		case "execute":
			handleExecute(req)
		case "read_resource":
			handleReadResource(req)
		case "health":
			handleHealth(req)
		default:
			sendError(req.ID, -32601, fmt.Sprintf("Method not found: %s", req.Method), nil)
		}
	}
}

func handleInitialize(req Request) {
	sendResponse(req.ID, map[string]interface{}{
		"name":         "my-adapter",
		"version":      "0.1.0",
		"capabilities": []string{"discover", "execute"},
		"status":       "ready",
	})
}

func handleDiscover(req Request) {
	sendResponse(req.ID, map[string]interface{}{
		"devices": []interface{}{},
	})
}

func handleExecute(req Request) {
	sendResponse(req.ID, map[string]interface{}{
		"success": true,
		"data":    map[string]interface{}{},
	})
}

func handleReadResource(req Request) {
	sendResponse(req.ID, map[string]interface{}{
		"mime_type": "application/json",
		"data":     map[string]interface{}{},
	})
}

func handleHealth(req Request) {
	sendResponse(req.ID, map[string]interface{}{
		"status":         "healthy",
		"devices":        map[string]string{},
		"uptime_seconds": 0,
		"last_error":     nil,
	})
}

func sendResponse(id *int, result interface{}) {
	resp := Response{JSONRPC: "2.0", ID: id, Result: result}
	data, _ := json.Marshal(resp)
	fmt.Println(string(data))
}

func sendError(id *int, code int, message string, errData interface{}) {
	resp := Response{JSONRPC: "2.0", ID: id, Error: &RPCError{Code: code, Message: message, Data: errData}}
	data, _ := json.Marshal(resp)
	fmt.Println(string(data))
}

func sendNotification(method string, params interface{}) {
	msg := map[string]interface{}{
		"jsonrpc": "2.0",
		"method":  method,
		"params":  params,
	}
	data, _ := json.Marshal(msg)
	fmt.Println(string(data))
}
