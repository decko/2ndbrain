package cmd

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/charmbracelet/log"
	"github.com/spf13/cobra"

	brainconfig "github.com/decko/2ndbrain/internal/config"
	wikiconfig "github.com/decko/wiki-go/config"
	"github.com/decko/wiki-go/server"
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
	docsDir := knowledgeDir
	if docsDir == "" {
		docsDir = "knowledge"
	}
	absDocsDir, err := filepath.Abs(docsDir)
	if err != nil {
		return fmt.Errorf("resolve knowledge dir: %w", err)
	}

	localConfigDir := filepath.Join(".", brainconfig.DirName)
	if _, err := os.Stat(localConfigDir); os.IsNotExist(err) {
		localConfigDir = brainconfig.GlobalDir
	}
	absConfigDir, err := filepath.Abs(localConfigDir)
	if err != nil {
		return fmt.Errorf("resolve config dir: %w", err)
	}

	if err := os.MkdirAll(filepath.Join(absConfigDir, "pages", "home"), 0o755); err != nil {
		return fmt.Errorf("create wiki pages dir: %w", err)
	}
	if err := os.MkdirAll(filepath.Join(absConfigDir, "temp"), 0o755); err != nil {
		return fmt.Errorf("create wiki temp dir: %w", err)
	}

	ensureHomepage(absConfigDir)

	wikiConfigPath := filepath.Join(absConfigDir, "config.yaml")
	*wikiconfig.ConfigFilePath = wikiConfigPath

	wikicfg := &wikiconfig.Config{}
	wikicfg.Server.Host = serveHost
	wikicfg.Server.Port = servePort
	wikicfg.Server.AllowInsecureCookies = true
	wikicfg.Wiki.RootDir = absConfigDir

	relDocsDir, err := filepath.Rel(absConfigDir, absDocsDir)
	if err != nil {
		return fmt.Errorf("compute relative docs path: %w", err)
	}
	wikicfg.Wiki.DocumentsDir = relDocsDir
	wikicfg.Wiki.Title = "2ndbrain"
	wikicfg.Wiki.Timezone = time.Now().Location().String()
	wikicfg.Wiki.Language = "en"
	wikicfg.Wiki.LogLevel = "info"
	wikicfg.Wiki.MaxVersions = 10
	wikicfg.Wiki.MaxUploadSize = 10

	handler, err := server.NewHandler(wikicfg)
	if err != nil {
		return fmt.Errorf("init wiki server: %w", err)
	}

	addr := fmt.Sprintf("%s:%d", serveHost, servePort)
	log.Info("Starting wiki", "addr", addr, "knowledge", absDocsDir)
	fmt.Printf("Wiki available at http://%s/\n", addr)

	if err := http.ListenAndServe(addr, handler); err != nil {
		return fmt.Errorf("server error: %w", err)
	}
	return nil
}

func ensureHomepage(configDir string) {
	homePath := filepath.Join(configDir, "pages", "home", "document.md")
	if _, err := os.Stat(homePath); err == nil {
		return
	}
	content := "# Welcome to 2ndbrain\n\nYour personal knowledge base.\n\nBrowse your knowledge in the sidebar, or use the search.\n"
	os.WriteFile(homePath, []byte(content), 0o644)
}
