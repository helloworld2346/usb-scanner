package deep

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestOCRIncludesStderr(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a shell script as a fake tesseract executable")
	}

	dir := t.TempDir()
	tesseractPath := filepath.Join(dir, "tesseract")
	if err := os.WriteFile(tesseractPath, []byte("#!/bin/sh\necho 'vie.traineddata missing' >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	inputPath := filepath.Join(dir, "input.png")
	if err := os.WriteFile(inputPath, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	_, err := ocr(context.Background(), inputPath)
	if err == nil || !strings.Contains(err.Error(), "vie.traineddata missing") {
		t.Fatalf("got error %v, want stderr detail", err)
	}
}
