package safety

import (
	"context"
	"testing"
	"time"
)

func TestJWTProvider_GenerateAndValidate(t *testing.T) {
	provider := NewJWTProvider("test-secret-key-32bytes-long!!", "edgeagent", time.Hour)

	token, err := provider.GenerateToken("agent-01", "operator")
	if err != nil {
		t.Fatalf("GenerateToken: %v", err)
	}
	if token == "" {
		t.Fatal("expected non-empty token")
	}

	caller, err := provider.Validate(context.Background(), token)
	if err != nil {
		t.Fatalf("Validate: %v", err)
	}

	if caller.Identity != "agent-01" {
		t.Errorf("identity = %q, want %q", caller.Identity, "agent-01")
	}
	if caller.Role != "operator" {
		t.Errorf("role = %q, want %q", caller.Role, "operator")
	}
	if caller.Source != "http" {
		t.Errorf("source = %q, want %q", caller.Source, "http")
	}
}

func TestJWTProvider_InvalidToken(t *testing.T) {
	provider := NewJWTProvider("test-secret", "edgeagent", time.Hour)

	_, err := provider.Validate(context.Background(), "invalid-token")
	if err == nil {
		t.Fatal("expected error for invalid token")
	}
}

func TestJWTProvider_EmptyToken(t *testing.T) {
	provider := NewJWTProvider("test-secret", "edgeagent", time.Hour)

	_, err := provider.Validate(context.Background(), "")
	if err == nil {
		t.Fatal("expected error for empty token")
	}
}

func TestJWTProvider_WrongSecret(t *testing.T) {
	provider1 := NewJWTProvider("secret-1", "edgeagent", time.Hour)
	provider2 := NewJWTProvider("secret-2", "edgeagent", time.Hour)

	token, err := provider1.GenerateToken("user", "admin")
	if err != nil {
		t.Fatalf("GenerateToken: %v", err)
	}

	_, err = provider2.Validate(context.Background(), token)
	if err == nil {
		t.Fatal("expected error for wrong secret")
	}
}

func TestJWTProvider_ExpiredToken(t *testing.T) {
	provider := NewJWTProvider("test-secret", "edgeagent", -time.Hour) // already expired

	token, err := provider.GenerateToken("user", "admin")
	if err != nil {
		t.Fatalf("GenerateToken: %v", err)
	}

	_, err = provider.Validate(context.Background(), token)
	if err == nil {
		t.Fatal("expected error for expired token")
	}
}

func TestJWTProvider_WrongIssuer(t *testing.T) {
	provider1 := NewJWTProvider("same-secret", "issuer-1", time.Hour)
	provider2 := NewJWTProvider("same-secret", "issuer-2", time.Hour)

	token, err := provider1.GenerateToken("user", "admin")
	if err != nil {
		t.Fatalf("GenerateToken: %v", err)
	}

	_, err = provider2.Validate(context.Background(), token)
	if err == nil {
		t.Fatal("expected error for wrong issuer")
	}
}

func TestAPIKeyProvider_ValidKey(t *testing.T) {
	provider := NewAPIKeyProvider()
	provider.AddKey("dashboard", "operator", "my-api-key-123", nil)

	caller, err := provider.Validate(context.Background(), "my-api-key-123")
	if err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if caller.Identity != "dashboard" {
		t.Errorf("identity = %q, want %q", caller.Identity, "dashboard")
	}
	if caller.Role != "operator" {
		t.Errorf("role = %q, want %q", caller.Role, "operator")
	}
}

func TestAPIKeyProvider_InvalidKey(t *testing.T) {
	provider := NewAPIKeyProvider()
	provider.AddKey("dashboard", "operator", "my-api-key-123", nil)

	_, err := provider.Validate(context.Background(), "wrong-key")
	if err == nil {
		t.Fatal("expected error for invalid key")
	}
}

func TestAPIKeyProvider_ExpiredKey(t *testing.T) {
	provider := NewAPIKeyProvider()
	expired := time.Now().Add(-time.Hour)
	provider.AddKey("old-key", "viewer", "expired-key", &expired)

	_, err := provider.Validate(context.Background(), "expired-key")
	if err == nil {
		t.Fatal("expected error for expired key")
	}
}

func TestCompositeProvider(t *testing.T) {
	jwt := NewJWTProvider("secret", "edgeagent", time.Hour)
	apiKey := NewAPIKeyProvider()
	apiKey.AddKey("dashboard", "operator", "api-key-123", nil)

	composite := NewCompositeProvider(jwt, apiKey)

	// API key should work
	caller, err := composite.Validate(context.Background(), "api-key-123")
	if err != nil {
		t.Fatalf("Validate API key: %v", err)
	}
	if caller.Identity != "dashboard" {
		t.Errorf("identity = %q, want %q", caller.Identity, "dashboard")
	}

	// JWT should work
	token, _ := jwt.GenerateToken("agent", "admin")
	caller, err = composite.Validate(context.Background(), token)
	if err != nil {
		t.Fatalf("Validate JWT: %v", err)
	}
	if caller.Identity != "agent" {
		t.Errorf("identity = %q, want %q", caller.Identity, "agent")
	}

	// Invalid should fail
	_, err = composite.Validate(context.Background(), "bad-token")
	if err == nil {
		t.Fatal("expected error for invalid token")
	}
}

func TestStdioAuth(t *testing.T) {
	caller := StdioAuth("")
	if caller.Role != "admin" {
		t.Errorf("default role = %q, want %q", caller.Role, "admin")
	}
	if caller.Source != "stdio" {
		t.Errorf("source = %q, want %q", caller.Source, "stdio")
	}

	caller = StdioAuth("operator")
	if caller.Role != "operator" {
		t.Errorf("custom role = %q, want %q", caller.Role, "operator")
	}
}
