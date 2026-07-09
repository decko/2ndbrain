package enrich

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// extractVideoID returns the video ID from a YouTube watch URL.
func extractVideoID(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	if parsed.Path != "/watch" {
		return ""
	}
	return parsed.Query().Get("v")
}

// buildYtdlpEnv returns os.Environ with ~/.deno/bin prepended to PATH.
func buildYtdlpEnv() []string {
	env := os.Environ()
	home, err := os.UserHomeDir()
	if err != nil {
		return env
	}
	denoBin := filepath.Join(home, ".deno", "bin")
	for idx, entry := range env {
		if strings.HasPrefix(entry, "PATH=") {
			env[idx] = "PATH=" + denoBin + ":" + entry[5:]
			return env
		}
	}
	return append(env, "PATH="+denoBin)
}
