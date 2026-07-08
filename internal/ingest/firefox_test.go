package ingest

import (
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/pierrec/lz4/v4"
)

func createTestRecoveryFile(t *testing.T, tabs []map[string]string) string {
	t.Helper()

	session := map[string]interface{}{
		"windows": []map[string]interface{}{
			{
				"tabs": buildTabEntries(tabs),
			},
		},
	}

	jsonData, err := json.Marshal(session)
	if err != nil {
		t.Fatalf("marshal session: %v", err)
	}

	compressed := make([]byte, lz4.CompressBlockBound(len(jsonData)))
	compressedSize, err := lz4.CompressBlock(jsonData, compressed, nil)
	if err != nil {
		t.Fatalf("lz4 compress: %v", err)
	}
	compressed = compressed[:compressedSize]

	dir := t.TempDir()
	path := filepath.Join(dir, "recovery.jsonlz4")

	file, err := os.Create(path)
	if err != nil {
		t.Fatalf("create file: %v", err)
	}
	defer file.Close()

	file.Write([]byte("mozLz40\x00"))
	sizeBytes := make([]byte, 4)
	binary.LittleEndian.PutUint32(sizeBytes, uint32(len(jsonData)))
	file.Write(sizeBytes)
	file.Write(compressed)

	return path
}

func buildTabEntries(tabs []map[string]string) []map[string]interface{} {
	var result []map[string]interface{}
	for _, tab := range tabs {
		entry := map[string]interface{}{
			"entries": []map[string]string{tab},
		}
		result = append(result, entry)
	}
	return result
}

func TestParseFirefoxTabs(t *testing.T) {
	path := createTestRecoveryFile(t, []map[string]string{
		{"url": "https://github.com/decko/2ndbrain", "title": "2ndbrain repo"},
		{"url": "https://www.youtube.com/watch?v=abc", "title": "Cool Video"},
		{"url": "https://example.com", "title": "Example"},
	})

	tabs, err := ParseFirefoxTabs(path)
	if err != nil {
		t.Fatalf("ParseFirefoxTabs: %v", err)
	}
	if len(tabs) != 3 {
		t.Fatalf("got %d tabs, want 3", len(tabs))
	}
	if tabs[0].URL != "https://github.com/decko/2ndbrain" {
		t.Errorf("tab[0].URL = %q", tabs[0].URL)
	}
	if tabs[0].Title != "2ndbrain repo" {
		t.Errorf("tab[0].Title = %q", tabs[0].Title)
	}
}

func TestParseFirefoxTabsDedup(t *testing.T) {
	path := createTestRecoveryFile(t, []map[string]string{
		{"url": "https://example.com", "title": "Example 1"},
		{"url": "https://example.com", "title": "Example 2"},
	})

	tabs, err := ParseFirefoxTabs(path)
	if err != nil {
		t.Fatalf("ParseFirefoxTabs: %v", err)
	}
	if len(tabs) != 1 {
		t.Errorf("got %d tabs, want 1 (dedup)", len(tabs))
	}
}

func TestParseFirefoxTabsSkipEmpty(t *testing.T) {
	path := createTestRecoveryFile(t, []map[string]string{
		{"url": "", "title": "No URL"},
		{"url": "https://example.com", "title": "Valid"},
	})

	tabs, err := ParseFirefoxTabs(path)
	if err != nil {
		t.Fatalf("ParseFirefoxTabs: %v", err)
	}
	if len(tabs) != 1 {
		t.Errorf("got %d tabs, want 1 (skip empty)", len(tabs))
	}
}
