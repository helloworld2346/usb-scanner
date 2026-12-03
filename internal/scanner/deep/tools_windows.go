package deep

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const stampFile = "tools.version"

// toolsDir giải nén vào %LOCALAPPDATA%\usb-scanner\tools — không ghi lên USB.
func toolsDir() string {
	base, err := os.UserCacheDir()
	if err != nil {
		base = os.TempDir()
	}
	return filepath.Join(base, "usb-scanner", "tools")
}

// Available check tools/tesseract.exe + pdftoppm.exe + pdfinfo.exe.
func Available() bool {
	dir := toolsDir()
	for _, b := range []string{"tesseract.exe", "pdftoppm.exe", "pdfinfo.exe"} {
		if st, err := os.Stat(filepath.Join(dir, b)); err != nil || st.IsDir() {
			return false
		}
	}
	return true
}

// ensureTools giải nén tools.dat trong dir -> dir/ khi version-stamp khác.
// dir chính là toolsDir() — tools.dat được EnsureToolsFromBlob ghi vào đây.
func ensureTools(dir string) error {
	dat := filepath.Join(dir, "tools.dat")
	st, err := os.Stat(dat)
	if err != nil {
		return nil // thiếu tools.dat -> deep tắt, không lỗi
	}
	stampPath := filepath.Join(dir, stampFile)
	want := fmt.Sprintf("%d-%d", st.Size(), st.ModTime().Unix())
	if got, err := os.ReadFile(stampPath); err == nil && string(got) == want {
		return nil // đã giải nén đúng version
	}
	zr, err := zip.OpenReader(dat)
	if err != nil {
		return err
	}
	defer zr.Close()
	for _, f := range zr.File {
		p := filepath.Join(dir, f.Name)
		if f.FileInfo().IsDir() {
			os.MkdirAll(p, 0o755)
			continue
		}
		os.MkdirAll(filepath.Dir(p), 0o755)
		rc, err := f.Open()
		if err != nil {
			return err
		}
		w, err := os.Create(p)
		if err == nil {
			io.Copy(w, rc)
			w.Close()
		}
		rc.Close()
	}
	return os.WriteFile(stampPath, []byte(want), 0o644)
}

// EnsureToolsFromBlob giải nén embedded zip thẳng vào toolsDir — không ghi tools.dat ra disk.
func EnsureToolsFromBlob(blob []byte) error {
	if len(blob) == 0 {
		return nil
	}
	dir := toolsDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	stampPath := filepath.Join(dir, stampFile)
	want := fmt.Sprintf("embed-%d", len(blob))
	if got, err := os.ReadFile(stampPath); err == nil && string(got) == want {
		return nil // đã giải nén đúng version
	}
	zr, err := zip.NewReader(bytes.NewReader(blob), int64(len(blob)))
	if err != nil {
		return err
	}
	for _, f := range zr.File {
		p := filepath.Join(dir, f.Name)
		if f.FileInfo().IsDir() {
			os.MkdirAll(p, 0o755)
			continue
		}
		os.MkdirAll(filepath.Dir(p), 0o755)
		rc, err := f.Open()
		if err != nil {
			return err
		}
		w, err := os.Create(p)
		if err == nil {
			io.Copy(w, rc)
			w.Close()
		}
		rc.Close()
	}
	return os.WriteFile(stampPath, []byte(want), 0o644)
}

// binPath ưu tiên toolsDir/<name>.exe, fallback PATH.
func binPath(name string) string {
	p := filepath.Join(toolsDir(), name+".exe")
	if _, err := os.Stat(p); err == nil {
		return p
	}
	return name
}
