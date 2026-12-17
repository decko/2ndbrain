package enrich

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

const DefaultChatBaseURL = "https://api.openai.com/v1"
const DefaultAPIKeyEnv = "OPENAI_API_KEY"
const DefaultTimeout = 120 * time.Second

var envNameRegexp = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// ChatOptions configures an OpenAI-compatible chat completions request.
type ChatOptions struct {
	Model     string
	BaseURL   string
	APIKeyEnv string
	Timeout   time.Duration
}

func (options ChatOptions) withDefaults() ChatOptions {
	if options.BaseURL == "" {
		options.BaseURL = DefaultChatBaseURL
	}
	if options.APIKeyEnv == "" {
		options.APIKeyEnv = DefaultAPIKeyEnv
	}
	if options.Timeout <= 0 {
		options.Timeout = DefaultTimeout
	}
	return options
}

// CompleteChat sends prompt to an OpenAI-compatible /chat/completions endpoint
// and returns the assistant message content.
func CompleteChat(ctx context.Context, prompt string, options ChatOptions) (string, error) {
	options = options.withDefaults()
	if strings.TrimSpace(options.Model) == "" {
		return "", fmt.Errorf("AI model not configured — set --model, ENRICH_MODEL, or enrich_model in .2ndbrain/config.yaml")
	}

	baseURL := strings.TrimRight(strings.TrimSpace(options.BaseURL), "/")
	if !strings.HasPrefix(baseURL, "http://") && !strings.HasPrefix(baseURL, "https://") {
		return "", fmt.Errorf("enrich_base_url must start with http:// or https://, got %q", options.BaseURL)
	}
	endpoint := baseURL + "/chat/completions"
	if strings.HasSuffix(baseURL, "/chat/completions") {
		endpoint = baseURL
	}

	apiKeyEnv, err := normalizeAPIKeyEnv(options.APIKeyEnv)
	if err != nil {
		return "", err
	}
	noAuth := strings.EqualFold(apiKeyEnv, "none") || apiKeyEnv == "-"
	apiKey := ""
	if !noAuth {
		apiKey = strings.TrimSpace(os.Getenv(apiKeyEnv))
		if apiKey == "" {
			return "", fmt.Errorf("%s is not set — set it, or set enrich_api_key_env: none for an unauthenticated endpoint", apiKeyEnv)
		}
	}

	requestBody := map[string]any{
		"model": options.Model,
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
	}
	body, err := json.Marshal(requestBody)
	if err != nil {
		return "", fmt.Errorf("encode AI request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("create AI request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}

	client := &http.Client{Timeout: options.Timeout}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("AI request to %s failed: %w", endpoint, err)
	}
	defer resp.Body.Close()

	responseBody, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return "", fmt.Errorf("read AI response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("AI API returned HTTP %d: %s", resp.StatusCode, aiErrorMessage(responseBody))
	}

	var completion chatCompletion
	if err := json.Unmarshal(responseBody, &completion); err != nil {
		return "", fmt.Errorf("parse AI response: %w", err)
	}
	if len(completion.Choices) == 0 {
		return "", fmt.Errorf("AI response contained no choices")
	}

	content := strings.TrimSpace(completion.Choices[0].Message.Content)
	if content == "" {
		return "", fmt.Errorf("AI response contained empty content")
	}
	return content, nil
}

type chatCompletion struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

// normalizeAPIKeyEnv accepts a bare env var name (OPENAI_API_KEY), an explicit
// reference ($OPENAI_API_KEY or ${OPENAI_API_KEY}), or "none" for no auth.
func normalizeAPIKeyEnv(value string) (string, error) {
	name := strings.TrimSpace(value)
	if strings.EqualFold(name, "none") || name == "-" {
		return name, nil
	}

	if strings.HasPrefix(name, "$") {
		name = strings.TrimPrefix(name, "$")
		if strings.HasPrefix(name, "{") || strings.HasSuffix(name, "}") {
			if len(name) < 2 || !strings.HasPrefix(name, "{") || !strings.HasSuffix(name, "}") {
				return "", fmt.Errorf("enrich_api_key_env must be an environment variable name, such as OPENAI_API_KEY")
			}
			name = strings.TrimPrefix(strings.TrimSuffix(name, "}"), "{")
		}
		name = strings.TrimSpace(name)
	}

	if !envNameRegexp.MatchString(name) {
		return "", fmt.Errorf("enrich_api_key_env must be an environment variable name, such as OPENAI_API_KEY")
	}
	return name, nil
}

func aiErrorMessage(body []byte) string {
	var parsed struct {
		Error json.RawMessage `json:"error"`
	}
	if err := json.Unmarshal(body, &parsed); err == nil && len(parsed.Error) > 0 {
		var object struct {
			Message string `json:"message"`
			Code    any    `json:"code"`
			Type    string `json:"type"`
		}
		if err := json.Unmarshal(parsed.Error, &object); err == nil && object.Message != "" {
			return object.Message
		}

		var text string
		if err := json.Unmarshal(parsed.Error, &text); err == nil && text != "" {
			return text
		}
	}

	message := strings.TrimSpace(string(body))
	if len(message) > 500 {
		message = message[:500] + "…"
	}
	if message == "" {
		return "empty response body"
	}
	return message
}
