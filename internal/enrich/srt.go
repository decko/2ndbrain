package enrich

import (
	"regexp"
	"strings"
)

var (
	sequenceNumRegexp = regexp.MustCompile(`^\d+$`)
	timestampRegexp   = regexp.MustCompile(`^\d{2}:\d{2}:\d{2}`)
	htmlTagRegexp     = regexp.MustCompile(`<[^>]+>`)
	sentenceEndRegexp = regexp.MustCompile(`([.!?])\s+`)
)

func SRTToText(srtContent string) string {
	if strings.TrimSpace(srtContent) == "" {
		return ""
	}
	lines := strings.Split(srtContent, "\n")
	var output []string
	prevLine := ""

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if sequenceNumRegexp.MatchString(line) {
			continue
		}
		if timestampRegexp.MatchString(line) {
			continue
		}
		line = htmlTagRegexp.ReplaceAllString(line, "")
		if line == "" {
			continue
		}
		if line != prevLine {
			output = append(output, line)
			prevLine = line
		}
	}
	return strings.Join(output, " ")
}

func AddParagraphs(text string) string {
	sentences := splitSentences(text)
	var paragraphs []string
	var current []string
	wordCount := 0

	for _, sentence := range sentences {
		current = append(current, sentence)
		wordCount += len(strings.Fields(sentence))
		if wordCount >= 90 {
			paragraphs = append(paragraphs, strings.Join(current, " "))
			current = nil
			wordCount = 0
		}
	}
	if len(current) > 0 {
		paragraphs = append(paragraphs, strings.Join(current, " "))
	}
	return strings.Join(paragraphs, "\n\n")
}

// splitSentences splits text at sentence-ending punctuation followed by whitespace,
// keeping the punctuation attached to each sentence.
func splitSentences(text string) []string {
	indices := sentenceEndRegexp.FindAllStringIndex(text, -1)
	if len(indices) == 0 {
		return []string{text}
	}

	var sentences []string
	start := 0
	for _, match := range indices {
		// match[0] is the start of the punctuation char, match[1] is end of whitespace.
		// Include the punctuation in the sentence, split after the whitespace.
		sentenceEnd := match[0] + 1 // include the [.!?]
		sentences = append(sentences, strings.TrimSpace(text[start:sentenceEnd]))
		start = match[1]
	}
	if start < len(text) {
		remaining := strings.TrimSpace(text[start:])
		if remaining != "" {
			sentences = append(sentences, remaining)
		}
	}
	return sentences
}
