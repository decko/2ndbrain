package enrich

import (
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/log"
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

// ExtractYouTube downloads subtitles via yt-dlp, converts SRT to paragraphed text.
func ExtractYouTube(rawURL string) (*ExtractionResult, error) {
	videoID := extractVideoID(rawURL)
	if videoID == "" {
		return nil, fmt.Errorf("no video ID found in %s", rawURL)
	}

	if _, err := exec.LookPath("yt-dlp"); err != nil {
		return nil, fmt.Errorf("yt-dlp not found — install it: https://github.com/yt-dlp/yt-dlp")
	}

	env := buildYtdlpEnv()

	titleCmd := exec.Command("yt-dlp", "--print", "%(title)s", "--skip-download",
		"--remote-components", "ejs:github", rawURL)
	titleCmd.Env = env
	titleOut, err := runWithTimeout(titleCmd, 30*time.Second)
	title := strings.TrimSpace(titleOut)
	if err != nil || title == "" {
		title = fmt.Sprintf("YouTube %s", videoID)
	}

	tmpBase := filepath.Join(os.TempDir(), "yt-ingest-"+videoID)

	var srtContent string
	language := "en"

	for attempt := 1; attempt <= 3; attempt++ {
		subCmd := exec.Command("yt-dlp",
			"--write-auto-sub", "--sub-lang", "pt,en",
			"--sub-format", "srt", "--convert-subs", "srt",
			"--skip-download", "--no-overwrites",
			"--remote-components", "ejs:github",
			"--output", tmpBase, rawURL)
		subCmd.Env = env
		runWithTimeout(subCmd, 60*time.Second)

		for _, candidate := range []struct {
			path string
			lang string
		}{
			{tmpBase + ".en.srt", "en"},
			{tmpBase + ".pt.srt", "pt"},
		} {
			data, readErr := os.ReadFile(candidate.path)
			if readErr == nil && len(data) > 0 {
				srtContent = string(data)
				language = candidate.lang
				if candidate.lang == "en" {
					break
				}
			}
		}

		if srtContent != "" {
			break
		}

		if attempt < 3 {
			delay := time.Duration(attempt*15) * time.Second
			log.Warn("Rate limited, retrying", "attempt", attempt, "delay", delay)
			time.Sleep(delay)
		}
	}

	for _, ext := range []string{".en.srt", ".pt.srt"} {
		os.Remove(tmpBase + ext)
	}

	if srtContent == "" {
		return nil, fmt.Errorf("no subtitles found for %s", rawURL)
	}

	text := SRTToText(srtContent)
	text = AddParagraphs(text)

	return &ExtractionResult{
		Title:    title,
		Text:     text,
		Language: language,
		Words:    len(strings.Fields(text)),
		Strategy: "youtube",
	}, nil
}

// runWithTimeout executes a command with a timeout, killing it if exceeded.
func runWithTimeout(command *exec.Cmd, timeout time.Duration) (string, error) {
	done := make(chan struct{})
	var output []byte
	var cmdErr error

	go func() {
		output, cmdErr = command.CombinedOutput()
		close(done)
	}()

	select {
	case <-done:
		return string(output), cmdErr
	case <-time.After(timeout):
		if command.Process != nil {
			command.Process.Kill()
		}
		return "", fmt.Errorf("command timed out after %v", timeout)
	}
}
