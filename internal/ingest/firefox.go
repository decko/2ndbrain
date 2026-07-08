package ingest

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/pierrec/lz4/v4"
)

// Tab represents a browser tab with its URL and title.
type Tab struct {
	URL   string
	Title string
}

const mozLz4Magic = "mozLz40\x00"

// ParseFirefoxTabs reads a Firefox recovery.jsonlz4 file and returns
// deduplicated tabs from all windows. Empty URLs are skipped.
func ParseFirefoxTabs(path string) ([]Tab, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read recovery file: %w", err)
	}

	if len(data) < 12 || string(data[:8]) != mozLz4Magic {
		return nil, fmt.Errorf("not a mozLz4 file")
	}

	uncompressedSize := binary.LittleEndian.Uint32(data[8:12])
	compressed := data[12:]

	decompressed := make([]byte, uncompressedSize)
	bytesRead, err := lz4.UncompressBlock(compressed, decompressed)
	if err != nil {
		return nil, fmt.Errorf("lz4 decompress: %w", err)
	}
	decompressed = decompressed[:bytesRead]

	var session firefoxSession
	if err := json.Unmarshal(decompressed, &session); err != nil {
		return nil, fmt.Errorf("parse session JSON: %w", err)
	}

	var tabs []Tab
	seenURLs := map[string]bool{}

	for _, window := range session.Windows {
		for _, tab := range window.Tabs {
			if len(tab.Entries) == 0 {
				continue
			}
			entry := tab.Entries[len(tab.Entries)-1]
			tabURL := entry.URL
			title := strings.TrimSpace(entry.Title)

			if tabURL == "" || seenURLs[tabURL] {
				continue
			}
			seenURLs[tabURL] = true
			tabs = append(tabs, Tab{URL: tabURL, Title: title})
		}
	}

	return tabs, nil
}

type firefoxSession struct {
	Windows []firefoxWindow `json:"windows"`
}

type firefoxWindow struct {
	Tabs []firefoxTab `json:"tabs"`
}

type firefoxTab struct {
	Entries []firefoxEntry `json:"entries"`
}

type firefoxEntry struct {
	URL   string `json:"url"`
	Title string `json:"title"`
}
