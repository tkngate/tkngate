package proxy

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"

	"tkngate/internal/config"
)

// The settings file new users start with has to work with the addresses the
// README and website tell them to use.
func TestStarterSettingsReachTheRightAddress(t *testing.T) {
	example, err := os.ReadFile("../../tkngate.example.yaml")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "tkngate.yaml"), example, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	viper.Reset()
	config.Cfg = config.Config{}
	t.Cleanup(func() { viper.Reset(); config.Cfg = config.Config{} })
	if err := config.LoadConfig(); err != nil {
		t.Fatal(err)
	}

	for path, want := range map[string]string{
		"/openai/v1/chat/completions":   "https://api.openai.com/v1/chat/completions",
		"/v1/chat/completions":          "https://api.openai.com/v1/chat/completions",
		"/anthropic/v1/messages":        "https://api.anthropic.com/v1/messages",
		"/deepseek/v1/chat/completions": "https://api.deepseek.com/v1/chat/completions",
		"/groq/v1/chat/completions":     "https://api.groq.com/openai/v1/chat/completions",
		"/gemini/chat/completions":      "https://generativelanguage.googleapis.com/v1beta/openai/chat/completions",
		"/gemini/v1/chat/completions":   "https://generativelanguage.googleapis.com/v1beta/openai/chat/completions",
	} {
		req := httptest.NewRequest("POST", path, nil)
		Director(req)
		if got := req.URL.String(); got != want {
			t.Errorf("%s\n  goes to  %s\n  want     %s", path, got, want)
		}
	}
}
