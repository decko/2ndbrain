package enrich

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestCompleteChatOpenAICompatible(t *testing.T) {
	t.Setenv("TEST_AI_KEY", "test-key")

	var authorization string
	var request chatCompletionRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("path = %s, want /v1/chat/completions", r.URL.Path)
		}

		authorization = r.Header.Get("Authorization")
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read request: %v", err)
		}
		if err := json.Unmarshal(body, &request); err != nil {
			t.Fatalf("decode request: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"summary\":\"Test.\",\"category\":\"security\",\"tags\":[\"security\"],\"key_points\":[\"One\"],\"content_type\":\"Article\"}"}}]}`))
	}))
	defer server.Close()

	result, err := CompleteChat(context.Background(), "prompt", ChatOptions{
		Model:     "test-model",
		BaseURL:   server.URL + "/v1",
		APIKeyEnv: "TEST_AI_KEY",
		Timeout:   5 * time.Second,
	})
	if err != nil {
		t.Fatalf("CompleteChat: %v", err)
	}
	if !strings.Contains(result, `"summary":"Test."`) {
		t.Errorf("unexpected result: %s", result)
	}
	if authorization != "Bearer test-key" {
		t.Errorf("Authorization = %q, want Bearer test-key", authorization)
	}
	if request.Model != "test-model" || len(request.Messages) != 1 || request.Messages[0].Content != "prompt" {
		t.Errorf("unexpected request: %+v", request)
	}
}

func TestCompleteChatNoAuthWhenAPIKeyEnvNone(t *testing.T) {
	var authorization string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authorization = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{}"}}]}`))
	}))
	defer server.Close()

	_, err := CompleteChat(context.Background(), "prompt", ChatOptions{
		Model:     "local-model",
		BaseURL:   server.URL + "/v1",
		APIKeyEnv: "none",
	})
	if err != nil {
		t.Fatalf("CompleteChat: %v", err)
	}
	if authorization != "" {
		t.Errorf("Authorization = %q, want empty", authorization)
	}
}

func TestCompleteChatErrorResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":{"message":"invalid API key"}}`))
	}))
	defer server.Close()

	_, err := CompleteChat(context.Background(), "prompt", ChatOptions{
		Model:     "test-model",
		BaseURL:   server.URL + "/v1",
		APIKeyEnv: "none",
	})
	if err == nil {
		t.Fatal("expected error for non-2xx response")
	}
	if !strings.Contains(err.Error(), "invalid API key") {
		t.Errorf("error = %q, want provider message", err)
	}
}

type chatCompletionRequest struct {
	Model    string `json:"model"`
	Messages []struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	} `json:"messages"`
}

func TestCompleteChatFailsWhenConfiguredAPIKeyEnvIsUnset(t *testing.T) {
	t.Setenv("TEST_MISSING_AI_KEY", "")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("server should not be called when the configured API key env var is missing")
	}))
	defer server.Close()

	_, err := CompleteChat(context.Background(), "prompt", ChatOptions{
		Model:     "test-model",
		BaseURL:   server.URL + "/v1/",
		APIKeyEnv: "TEST_MISSING_AI_KEY",
	})
	if err == nil {
		t.Fatal("expected error for missing API key")
	}
	if !strings.Contains(err.Error(), "TEST_MISSING_AI_KEY") {
		t.Errorf("error = %q, want missing env var name", err)
	}
}

func TestCompleteChatRejectsInvalidBaseURL(t *testing.T) {
	_, err := CompleteChat(context.Background(), "prompt", ChatOptions{
		Model:     "test-model",
		BaseURL:   "localhost:11434/v1",
		APIKeyEnv: "none",
	})
	if err == nil {
		t.Fatal("expected error for missing scheme")
	}
}

func TestCompleteChatEmptyChoices(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[]}`))
	}))
	defer server.Close()

	_, err := CompleteChat(context.Background(), "prompt", ChatOptions{
		Model:     "test-model",
		BaseURL:   server.URL + "/v1",
		APIKeyEnv: "none",
	})
	if err == nil {
		t.Fatal("expected error for empty choices")
	}
}

func TestCompleteChatNonJSONErrorBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte("<html>bad gateway</html>"))
	}))
	defer server.Close()

	_, err := CompleteChat(context.Background(), "prompt", ChatOptions{
		Model:     "test-model",
		BaseURL:   server.URL + "/v1",
		APIKeyEnv: "none",
	})
	if err == nil {
		t.Fatal("expected error for non-2xx response")
	}
	if !strings.Contains(err.Error(), "bad gateway") {
		t.Errorf("error = %q, want response body", err)
	}
}

func TestCompleteChatAcceptsDollarPrefixedAPIKeyEnv(t *testing.T) {
	t.Setenv("TEST_AI_KEY", "test-key")

	for _, value := range []string{"$TEST_AI_KEY", "${TEST_AI_KEY}"} {
		t.Run(value, func(t *testing.T) {
			var authorization string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				authorization = r.Header.Get("Authorization")
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{}"}}]}`))
			}))
			defer server.Close()

			_, err := CompleteChat(context.Background(), "prompt", ChatOptions{
				Model:     "test-model",
				BaseURL:   server.URL + "/v1",
				APIKeyEnv: value,
			})
			if err != nil {
				t.Fatalf("CompleteChat: %v", err)
			}
			if authorization != "Bearer test-key" {
				t.Errorf("Authorization = %q, want Bearer test-key", authorization)
			}
		})
	}
}

func TestNormalizeAPIKeyEnvRejectsSecretValue(t *testing.T) {
	_, err := normalizeAPIKeyEnv("sk-this-looks-like-a-secret")
	if err == nil {
		t.Fatal("expected error for secret-like value")
	}
	if strings.Contains(err.Error(), "sk-this-looks-like-a-secret") {
		t.Fatalf("error leaked secret value: %q", err)
	}
}
