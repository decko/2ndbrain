package cmd

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/charmbracelet/log"
	"github.com/spf13/cobra"

	brainconfig "github.com/decko/2ndbrain/internal/config"
	wikiconfig "wiki-go/config"
	"wiki-go/server"
)

var (
	servePort int
	serveHost string
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the wiki UI for the knowledge base",
	RunE:  runServe,
}

func init() {
	rootCmd.AddCommand(serveCmd)
	serveCmd.Flags().IntVar(&servePort, "port", 8080, "HTTP port")
	serveCmd.Flags().StringVar(&serveHost, "host", "localhost", "HTTP host")
}

func runServe(command *cobra.Command, args []string) error {
	absKnowledgeDir, err := filepath.Abs(knowledgeDir)
	if err != nil {
		return fmt.Errorf("resolve knowledge dir: %w", err)
	}

	localConfigDir := filepath.Join(".", brainconfig.DirName)
	if _, err := os.Stat(localConfigDir); os.IsNotExist(err) {
		cfg, loadErr := brainconfig.Load()
		if loadErr != nil || cfg == nil {
			return fmt.Errorf("no knowledge dir configured — run: 2ndbrain init")
		}
		localConfigDir = brainconfig.GlobalDir
	}

	wikiDataDir := filepath.Join(localConfigDir, "wiki")
	if err := os.MkdirAll(filepath.Join(wikiDataDir, "pages", "home"), 0o755); err != nil {
		return fmt.Errorf("create wiki data dir: %w", err)
	}
	if err := os.MkdirAll(filepath.Join(wikiDataDir, "temp"), 0o755); err != nil {
		return fmt.Errorf("create wiki temp dir: %w", err)
	}

	ensureHomepage(wikiDataDir)

	wikiConfigPath := filepath.Join(wikiDataDir, "config.yaml")
	*wikiconfig.ConfigFilePath = wikiConfigPath

	wikicfg := &wikiconfig.Config{}
	wikicfg.Server.Host = serveHost
	wikicfg.Server.Port = servePort
	wikicfg.Server.AllowInsecureCookies = true
	wikicfg.Wiki.RootDir = wikiDataDir
	wikicfg.Wiki.DocumentsDir = absKnowledgeDir
	wikicfg.Wiki.Title = "2ndbrain"
	wikicfg.Wiki.Timezone = "America/Sao_Paulo"
	wikicfg.Wiki.Language = "en"
	wikicfg.Wiki.LogLevel = "info"
	wikicfg.Wiki.MaxVersions = 10
	wikicfg.Wiki.MaxUploadSize = 10

	handler, err := server.NewHandler(wikicfg)
	if err != nil {
		return fmt.Errorf("init wiki server: %w", err)
	}

	addr := fmt.Sprintf("%s:%d", serveHost, servePort)
	log.Info("Starting wiki", "addr", addr, "knowledge", absKnowledgeDir)
	fmt.Printf("Wiki available at http://%s/\n", addr)

	if err := http.ListenAndServe(addr, handler); err != nil {
		return fmt.Errorf("server error: %w", err)
	}
	return nil
}

func ensureHomepage(wikiDataDir string) {
	homePath := filepath.Join(wikiDataDir, "pages", "home", "document.md")
	if _, err := os.Stat(homePath); err == nil {
		return
	}
	content := "# Welcome to 2ndbrain\n\nYour personal knowledge base.\n\nBrowse your knowledge in the sidebar, or use the search.\n"
	os.WriteFile(homePath, []byte(content), 0o644)
}
