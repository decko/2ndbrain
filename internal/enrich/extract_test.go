package enrich

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestExtractOrchestrator(t *testing.T) {
	html := `<!DOCTYPE html>
<html><head><title>Orchestrator Test</title></head>
<body>
<article>
<p>This is a test article with enough content to be extracted by the trafilatura engine.
It needs multiple sentences to work properly as a content extraction test.
The orchestrator should detect this as a web strategy and call ExtractWeb.</p>
</article>
</body></html>`

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "text/html")
		writer.Write([]byte(html))
	}))
	defer server.Close()

	result, err := Extract(server.URL)
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if result == nil {
		t.Fatal("Extract returned nil")
	}
	if result.Strategy != "web" {
		t.Errorf("Strategy = %q, want 'web'", result.Strategy)
	}
}
