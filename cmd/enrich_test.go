package cmd

import (
	"os"
	"testing"

	"github.com/decko/2ndbrain/internal/config"
)

func TestResolveEnrichOptionsFromConfig(t *testing.T) {
	withEnrichGlobals(t, func() {
		dir := t.TempDir()
		configDir = dir
		if err := config.Save(dir, &config.Config{
			KnowledgeDir:         "knowledge",
			EnrichModel:          "config-model",
			EnrichBaseURL:        "https://example.test/v1",
			EnrichAPIKeyEnv:      "CONFIG_KEY",
			EnrichTimeoutSeconds: 7,
		}); err != nil {
			t.Fatal(err)
		}

		options, err := resolveEnrichOptions()
		if err != nil {
			t.Fatalf("resolveEnrichOptions: %v", err)
		}
		if options.Model != "config-model" || options.BaseURL != "https://example.test/v1" || options.APIKeyEnv != "CONFIG_KEY" {
			t.Errorf("unexpected options: %+v", options)
		}
		if got := options.Timeout.Seconds(); got != 7 {
			t.Errorf("timeout = %v, want 7s", got)
		}
	})
}

func TestResolveEnrichOptionsEnvOverridesConfig(t *testing.T) {
	withEnrichGlobals(t, func() {
		dir := t.TempDir()
		configDir = dir
		if err := config.Save(dir, &config.Config{
			KnowledgeDir:         "knowledge",
			EnrichModel:          "config-model",
			EnrichBaseURL:        "https://config.test/v1",
			EnrichAPIKeyEnv:      "CONFIG_KEY",
			EnrichTimeoutSeconds: 7,
		}); err != nil {
			t.Fatal(err)
		}

		t.Setenv("ENRICH_MODEL", "env-model")
		t.Setenv("ENRICH_BASE_URL", "https://env.test/v1")
		t.Setenv("ENRICH_API_KEY_ENV", "ENV_KEY")
		t.Setenv("ENRICH_TIMEOUT_SECONDS", "9")

		options, err := resolveEnrichOptions()
		if err != nil {
			t.Fatalf("resolveEnrichOptions: %v", err)
		}
		if options.Model != "env-model" || options.BaseURL != "https://env.test/v1" || options.APIKeyEnv != "ENV_KEY" {
			t.Errorf("unexpected options: %+v", options)
		}
		if got := options.Timeout.Seconds(); got != 9 {
			t.Errorf("timeout = %v, want 9s", got)
		}

		modelFlag = "flag-model"
		options, err = resolveEnrichOptions()
		if err != nil {
			t.Fatalf("resolveEnrichOptions with flag: %v", err)
		}
		if options.Model != "flag-model" {
			t.Errorf("model = %q, want flag-model", options.Model)
		}
	})
}

func TestResolveEnrichOptionsRequiresModel(t *testing.T) {
	withEnrichGlobals(t, func() {
		configDir = t.TempDir()
		_, err := resolveEnrichOptions()
		if err == nil {
			t.Fatal("expected missing model error")
		}
	})
}

func TestResolveEnrichOptionsRejectsInvalidTimeoutEnv(t *testing.T) {
	withEnrichGlobals(t, func() {
		configDir = t.TempDir()
		modelFlag = "model"
		t.Setenv("ENRICH_TIMEOUT_SECONDS", "nope")
		_, err := resolveEnrichOptions()
		if err == nil {
			t.Fatal("expected invalid timeout error")
		}
	})
}

func withEnrichGlobals(t *testing.T, fn func()) {
	t.Helper()
	oldConfigDir := configDir
	oldModelFlag := modelFlag
	oldEnv := map[string]string{}
	for _, key := range []string{"ENRICH_MODEL", "ENRICH_BASE_URL", "ENRICH_API_KEY_ENV", "ENRICH_TIMEOUT_SECONDS"} {
		oldEnv[key] = os.Getenv(key)
		_ = os.Unsetenv(key)
	}
	defer func() {
		configDir = oldConfigDir
		modelFlag = oldModelFlag
		for key, value := range oldEnv {
			if value == "" {
				_ = os.Unsetenv(key)
			} else {
				_ = os.Setenv(key, value)
			}
		}
	}()
	fn()
}
