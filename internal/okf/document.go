package okf

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type Document struct {
	Type            string   `yaml:"type"`
	Title           string   `yaml:"title"`
	Description     string   `yaml:"description,omitempty"`
	Resource        string   `yaml:"resource,omitempty"`
	Tags            []string `yaml:"tags"`
	Status          string   `yaml:"status,omitempty"`
	NeedsEnrichment bool     `yaml:"needs_enrichment,omitempty"`
	Timestamp       string   `yaml:"timestamp"`
}

func ParseDocument(data []byte) (Document, error) {
	content := string(data)
	if !strings.HasPrefix(content, "---\n") {
		return Document{}, fmt.Errorf("missing frontmatter delimiter")
	}
	end := strings.Index(content[4:], "\n---")
	if end == -1 {
		return Document{}, fmt.Errorf("missing closing frontmatter delimiter")
	}
	frontmatter := content[4 : 4+end]

	var doc Document
	if err := yaml.Unmarshal([]byte(frontmatter), &doc); err != nil {
		return Document{}, fmt.Errorf("parse frontmatter: %w", err)
	}
	return doc, nil
}

func (doc Document) Serialize(body string) string {
	var builder strings.Builder
	builder.WriteString("---\n")
	builder.WriteString(fmt.Sprintf("type: %s\n", doc.Type))
	builder.WriteString(fmt.Sprintf("title: %q\n", doc.Title))
	if doc.Description != "" {
		builder.WriteString(fmt.Sprintf("description: %q\n", doc.Description))
	}
	if doc.Resource != "" {
		builder.WriteString(fmt.Sprintf("resource: %s\n", doc.Resource))
	}
	tagsJSON, _ := json.Marshal(doc.Tags)
	builder.WriteString(fmt.Sprintf("tags: %s\n", string(tagsJSON)))
	if doc.Status != "" {
		builder.WriteString(fmt.Sprintf("status: %s\n", doc.Status))
	}
	if doc.NeedsEnrichment {
		builder.WriteString("needs_enrichment: true\n")
	}
	builder.WriteString(fmt.Sprintf("timestamp: %s\n", doc.Timestamp))
	builder.WriteString("---\n\n")
	builder.WriteString(body)
	return builder.String()
}

func WriteDocument(dir string, slug string, doc Document, body string) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create directory %s: %w", dir, err)
	}

	path := filepath.Join(dir, slug+".md")
	counter := 1
	for {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			break
		}
		path = filepath.Join(dir, fmt.Sprintf("%s-%d.md", slug, counter))
		counter++
	}

	content := doc.Serialize(body)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return "", fmt.Errorf("write %s: %w", path, err)
	}
	return path, nil
}
