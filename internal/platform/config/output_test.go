package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOutputDir(t *testing.T) {
	exeDir := t.TempDir()

	t.Run("default", func(t *testing.T) {
		want := filepath.Join(exeDir, "scanner")
		if got := OutputDir(exeDir, ""); got != want {
			t.Fatalf("OutputDir(%q, \"\") = %q, want %q", exeDir, got, want)
		}
	})

	t.Run("relative configured path", func(t *testing.T) {
		want := filepath.Join(exeDir, "reports")
		if got := OutputDir(exeDir, "reports"); got != want {
			t.Fatalf("OutputDir(%q, \"reports\") = %q, want %q", exeDir, got, want)
		}
	})

	t.Run("binary collision", func(t *testing.T) {
		binaryPath := filepath.Join(exeDir, "scanner")
		if err := os.WriteFile(binaryPath, []byte("binary"), 0o755); err != nil {
			t.Fatal(err)
		}
		want := binaryPath + "_out"
		if got := OutputDir(exeDir, ""); got != want {
			t.Fatalf("OutputDir(%q, \"\") = %q, want %q", exeDir, got, want)
		}
	})

	t.Run("existing directory", func(t *testing.T) {
		dir := filepath.Join(exeDir, "reports")
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if got := OutputDir(exeDir, dir); got != dir {
			t.Fatalf("OutputDir(%q, %q) = %q, want %q", exeDir, dir, got, dir)
		}
	})
}
