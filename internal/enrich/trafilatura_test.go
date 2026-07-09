package enrich

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestExtractWeb(t *testing.T) {
	html := `<!DOCTYPE html>
<html><head><title>Test Article</title></head>
<body>
<article>
<h1>Test Article</h1>
<p>This is the main content of the article. It has enough text to be extracted by trafilatura.
The content extraction library needs a minimum amount of text to consider this a valid article.
Here is some more content to make sure we pass the minimum threshold for extraction.</p>
<p>Another paragraph with more meaningful content about the topic at hand.
This paragraph discusses important details that should be preserved in the extraction.
We want to make sure that multi-paragraph articles are handled correctly.</p>
</article>
</body></html>`

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "text/html")
		writer.Write([]byte(html))
	}))
	defer server.Close()

	result, err := ExtractWeb(server.URL)
	if err != nil {
		t.Fatalf("ExtractWeb: %v", err)
	}
	if result == nil {
		t.Fatal("ExtractWeb returned nil")
	}
	if result.Title != "Test Article" {
		t.Errorf("Title = %q, want 'Test Article'", result.Title)
	}
	if result.Strategy != "web" {
		t.Errorf("Strategy = %q, want 'web'", result.Strategy)
	}
	if len(result.Text) == 0 {
		t.Error("Text is empty")
	}
	if result.Words == 0 {
		t.Error("Words is 0")
	}
}

func TestExtractWebBadURL(t *testing.T) {
	result, err := ExtractWeb("http://localhost:1/nonexistent")
	if err == nil && result != nil {
		t.Error("expected error or nil result for bad URL")
	}
}

func TestNormalizeArxivURL(t *testing.T) {
	normalized := normalizeArxivURL("https://arxiv.org/pdf/2301.12345")
	if normalized != "https://arxiv.org/abs/2301.12345" {
		t.Errorf("normalizeArxivURL pdf = %q, want abs URL", normalized)
	}

	normalized2 := normalizeArxivURL("https://arxiv.org/abs/2301.12345")
	if normalized2 != "https://arxiv.org/abs/2301.12345" {
		t.Errorf("normalizeArxivURL abs = %q, want unchanged", normalized2)
	}
}
