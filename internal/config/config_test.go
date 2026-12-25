package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
)

// On macOS and Linux the program is a file called "tkngate" and usually sits in
// the folder it is started from. It must not be read as the settings file.
func TestProgramFileIsNotReadAsSettings(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)
	viper.Reset()
	t.Cleanup(viper.Reset)

	if err := os.WriteFile(filepath.Join(dir, "tkngate"), []byte("\x7fELF\x00\x01: not: yaml\n\t-"), 0o755); err != nil {
		t.Fatal(err)
	}
	if FileExists() {
		t.Error("the program was taken for a settings file")
	}
	if err := LoadConfig(); err != nil {
		t.Errorf("LoadConfig failed next to the program: %v", err)
	}
}

func TestFileExistsFindsSettings(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)
	if err := os.WriteFile("tkngate.yaml", []byte("server:\n  port: 1234\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if !FileExists() {
		t.Error("tkngate.yaml was not found")
	}
}
