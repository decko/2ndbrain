package enrich

import (
	"strings"
	"testing"
)

func TestSRTToText(t *testing.T) {
	srt := "1\n00:00:01,000 --> 00:00:04,000\nHello world.\n\n2\n00:00:04,000 --> 00:00:07,000\nHello world.\n\n3\n00:00:07,000 --> 00:00:10,000\nThis is a test.\n\n4\n00:00:10,000 --> 00:00:13,000\nWith <b>HTML</b> tags.\n"

	got := SRTToText(srt)
	if got != "Hello world. This is a test. With HTML tags." {
		t.Errorf("SRTToText = %q", got)
	}
}

func TestSRTToTextEmpty(t *testing.T) {
	got := SRTToText("")
	if got != "" {
		t.Errorf("SRTToText empty = %q, want empty", got)
	}
}

func TestAddParagraphs(t *testing.T) {
	words := make([]string, 200)
	for idx := range words {
		words[idx] = "word"
	}
	sentence1 := strings.Join(words[:95], " ") + "."
	sentence2 := strings.Join(words[:95], " ") + "."
	text := sentence1 + " " + sentence2

	result := AddParagraphs(text)
	paragraphs := strings.Split(result, "\n\n")
	if len(paragraphs) < 2 {
		t.Errorf("expected at least 2 paragraphs, got %d", len(paragraphs))
	}
}

func TestAddParagraphsShortText(t *testing.T) {
	text := "Short sentence. Another one."
	result := AddParagraphs(text)
	if strings.Contains(result, "\n\n") {
		t.Error("short text should be a single paragraph")
	}
}
