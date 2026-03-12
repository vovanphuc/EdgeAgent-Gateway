package contract

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"testing"
	"time"
)

// testAdapter wraps a subprocess adapter for contract testing.
type testAdapter struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	reader *bufio.Scanner
	mu     sync.Mutex
	nextID int
}

type rpcRequest struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      int         `json:"id"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      *int        `json:"id"`
	Result  interface{} `json:"result,omitempty"`
	Error   *rpcError   `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func startTestAdapter(t *testing.T) *testAdapter {
	t.Helper()

	// Use the built-in simulator as the test adapter by default.
	// Can be overridden with -adapter-binary flag.
	binary := os.Getenv("ADAPTER_BINARY")
	if binary == "" {
		binary = "../../bin/edgeagent-simulator"
	}

	// Check binary exists
	if _, err := os.Stat(binary); os.IsNotExist(err) {
		t.Skipf("adapter binary not found at %s — run 'make build-simulator' first", binary)
	}

	cmd := exec.Command(binary)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatalf("failed to create stdin pipe: %v", err)
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatalf("failed to create stdout pipe: %v", err)
	}
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		t.Fatalf("failed to start adapter: %v", err)
	}

	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 4*1024*1024), 4*1024*1024)

	return &testAdapter{
		cmd:    cmd,
		stdin:  stdin,
		reader: scanner,
	}
}

func (a *testAdapter) Stop() {
	a.stdin.Close()
	a.cmd.Process.Kill()
	a.cmd.Wait()
}

func (a *testAdapter) Call(t *testing.T, method string, params interface{}) rpcResponse {
	t.Helper()
	resp := a.CallRaw(t, method, params)
	if resp.Error != nil {
		t.Fatalf("unexpected error from %s: code=%d message=%s", method, resp.Error.Code, resp.Error.Message)
	}
	return resp
}

func (a *testAdapter) CallRaw(t *testing.T, method string, params interface{}) rpcResponse {
	t.Helper()

	a.mu.Lock()
	a.nextID++
	id := a.nextID
	a.mu.Unlock()

	req := rpcRequest{
		JSONRPC: "2.0",
		ID:      id,
		Method:  method,
		Params:  params,
	}

	data, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("failed to marshal request: %v", err)
	}

	if _, err := fmt.Fprintf(a.stdin, "%s\n", data); err != nil {
		t.Fatalf("failed to write to adapter stdin: %v", err)
	}

	return a.ReadResponse(t, 5*time.Second)
}

func (a *testAdapter) SendRaw(t *testing.T, data []byte) {
	t.Helper()
	if _, err := fmt.Fprintf(a.stdin, "%s\n", data); err != nil {
		t.Fatalf("failed to write raw data to adapter: %v", err)
	}
}

func (a *testAdapter) ReadResponse(t *testing.T, timeout time.Duration) rpcResponse {
	t.Helper()

	done := make(chan rpcResponse, 1)
	errCh := make(chan error, 1)

	go func() {
		if a.reader.Scan() {
			var resp rpcResponse
			if err := json.Unmarshal(a.reader.Bytes(), &resp); err != nil {
				errCh <- fmt.Errorf("failed to parse response: %w (raw: %s)", err, a.reader.Text())
				return
			}
			done <- resp
		} else {
			errCh <- fmt.Errorf("adapter stdout closed: %v", a.reader.Err())
		}
	}()

	select {
	case resp := <-done:
		return resp
	case err := <-errCh:
		t.Fatal(err)
		return rpcResponse{}
	case <-time.After(timeout):
		t.Fatalf("timeout waiting for adapter response (%v)", timeout)
		return rpcResponse{}
	}
}
