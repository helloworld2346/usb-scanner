package deep

import "os/exec"

func toolsDir() string { return "" }

// Available trên macOS: check PATH (brew tesseract + poppler).
func Available() bool {
	for _, b := range []string{"tesseract", "pdftoppm", "pdfinfo"} {
		if _, err := exec.LookPath(b); err != nil {
			return false
		}
	}
	return true
}

func ensureTools(string) error { return nil } // macOS dùng PATH

func binPath(name string) string { return name }

// EnsureToolsFromBlob no-op trên unix — tools lấy từ PATH.
func EnsureToolsFromBlob([]byte) error { return nil }
