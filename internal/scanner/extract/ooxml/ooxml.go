package ooxml

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Extract đọc text từ file OOXML (docx/xlsx/pptx) qua zip stream.
// Chỉ đọc các part XML chứa nội dung: word/document.xml, xl/sharedStrings.xml,
// xl/worksheets/*, ppt/slides/*.
func Extract(path string) (string, error) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return "", err
	}
	defer zr.Close()

	var sb strings.Builder
	for _, f := range zr.File {
		if !isContentPart(f.Name) {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			continue
		}
		text, err := xmlText(rc)
		rc.Close()
		if err == nil {
			sb.WriteString(text)
			sb.WriteByte('\n')
		}
	}
	return sb.String(), nil
}

// ExtractMedia extracts embedded Office images for deep OCR.
func ExtractMedia(path, destDir string) ([]string, error) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	defer zr.Close()

	var out []string
	for _, f := range zr.File {
		if !isMediaPart(f.Name) {
			continue
		}
		ext := strings.ToLower(filepath.Ext(f.Name))
		switch ext {
		case ".png", ".jpg", ".jpeg", ".tif", ".tiff", ".bmp", ".gif":
		default:
			continue
		}
		if err := os.MkdirAll(destDir, 0o755); err != nil {
			return out, err
		}
		dst := filepath.Join(destDir, filepath.Base(f.Name))
		rc, err := f.Open()
		if err != nil {
			continue
		}
		w, err := os.Create(dst)
		if err != nil {
			rc.Close()
			continue
		}
		_, err = io.Copy(w, rc)
		w.Close()
		rc.Close()
		if err == nil {
			out = append(out, dst)
		}
	}
	return out, nil
}

func isMediaPart(name string) bool {
	return strings.HasPrefix(name, "word/media/") ||
		strings.HasPrefix(name, "xl/media/") ||
		strings.HasPrefix(name, "ppt/media/")
}

func isContentPart(name string) bool {
	return strings.HasPrefix(name, "word/") ||
		strings.HasPrefix(name, "xl/") ||
		strings.HasPrefix(name, "ppt/slides/")
}

// xmlText stream-parse XML, gom CharData.
func xmlText(r io.Reader) (string, error) {
	var sb strings.Builder
	dec := xml.NewDecoder(r)
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return sb.String(), err
		}
		if cd, ok := tok.(xml.CharData); ok {
			if t := bytes.TrimSpace(cd); len(t) > 0 {
				sb.Write(t)
				sb.WriteByte(' ')
			}
		}
	}
	return sb.String(), nil
}
