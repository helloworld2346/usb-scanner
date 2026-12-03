package deep

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const stampFile = "tools.version"

func toolsDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "tools"
	}
	return filepath.Join(filepath.Dir(exe), "tools")
}

// Available check exeDir/tools/tesseract.exe + pdftoppm.exe.
func Available() bool {
	dir := toolsDir()
	for _, b := range []string{"tesseract.exe", "pdftoppm.exe", "pdfinfo.exe"} {
		if st, err := os.Stat(filepath.Join(dir, b)); err != nil || st.IsDir() {
			return false
		}
	}
	return true
}

// ensureTools giải nén tools.dat -> exeDir/tools/ khi version-stamp khác.
func ensureTools(exeDir string) error {
	dat := filepath.Join(exeDir, "tools.dat")
	st, err := os.Stat(dat)
	if err != nil {
		return nil // thiếu tools.dat -> deep tắt, không lỗi
	}
	stampPath := filepath.Join(exeDir, "tools", stampFile)
	want := fmt.Sprintf("%d-%d", st.Size(), st.ModTime().Unix())
	if got, err := os.ReadFile(stampPath); err == nil && string(got) == want {
		return nil // đã giải nén đúng version
	}
	zr, err := zip.OpenReader(dat)
	if err != nil {
		return err
	}
	defer zr.Close()
	dest := filepath.Join(exeDir, "tools")
	for _, f := range zr.File {
		p := filepath.Join(dest, f.Name)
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

// binPath ưu tiên exeDir/tools/<name>.exe.
func binPath(name string) string {
	p := filepath.Join(toolsDir(), name+".exe")
	if _, err := os.Stat(p); err == nil {
		return p
	}
	return name
}

// EnsureToolsFromBlob ghi embedded zip ra exeDir/tools.dat rồi giải nén.
func EnsureToolsFromBlob(exeDir string, blob []byte) error {
	if len(blob) == 0 {
		return nil
	}
	dat := filepath.Join(exeDir, "tools.dat")
	if _, err := os.Stat(dat); err != nil {
		if err := os.WriteFile(dat, blob, 0o644); err != nil {
			return err
		}
	}
	return ensureTools(exeDir) // logic cũ: check stamp -> unzip -> tools/
}
