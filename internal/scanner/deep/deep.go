package deep  
  
import (  
	"context"  
	"fmt"  
	"image"  
	_ "image/gif"  
	_ "image/jpeg"  
	_ "image/png"  
	"io"  
	"os"  
	"os/exec"  
	"path/filepath"  
	"strings"  
	"time"  
  
	_ "golang.org/x/image/bmp"  
	_ "golang.org/x/image/tiff"  
)  
  
// ToolsDir thư mục chứa tesseract + pdftoppm (Windows: exeDir/tools).  
// Trên macOS trả "" — binary tìm qua PATH.  
func ToolsDir() string { return toolsDir() }  
  
// EnsureTools giải nén exeDir/tools.dat -> exeDir/tools/ khi chưa có  
// hoặc version-stamp khác. Trên macOS no-op (dùng PATH).  
func EnsureTools(exeDir string) error { return ensureTools(exeDir) }  
  
// Options giới hạn deep queue (map từ config.Deep + scan_scope).  
type Options struct {  
	TimeoutSec  int  
	MaxPages    int  
	MaxRenderMP int  
	ScanScope   string // first_page | header_footer | full  
	TempDir     string // exeDir/scanner/tmp — KHÔNG dùng %TEMP%  
}  
  
// OCRText text OCR kèm nguồn (spec §3.2).  
type OCRText struct {  
	Source string // "strip" | "region" | "body"  
	Text   string  
}  
  
// ScanPDF render PDF -> OCR theo scan_scope. Trả các đoạn text gắn nguồn.  
func ScanPDF(ctx context.Context, path string, opt Options) ([]OCRText, error) {  
	if !Available() {  
		return nil, fmt.Errorf("OCR_UNAVAILABLE")  
	}  
	if opt.TimeoutSec <= 0 {  
		opt.TimeoutSec = 60  
	}  
	ctx, cancel := context.WithTimeout(ctx, time.Duration(opt.TimeoutSec)*time.Second)  
	defer cancel()  
  
	tmp, err := os.MkdirTemp(opt.TempDir, "deep-*")  
	if err != nil {  
		return nil, err  
	}  
	defer os.RemoveAll(tmp)  
  
	pages := renderPages(path, opt)  
	var out []OCRText  
	for _, pg := range pages {  
		select {  
		case <-ctx.Done():  
			return out, ctx.Err()  
		default:  
		}  
		img, err := renderPage(ctx, path, pg, tmp)  
		if err != nil {  
			continue  
		}  
		texts, err := ocrImage(ctx, img, tmp, opt)  
		if err == nil {  
			out = append(out, texts...)  
		}  
	}  
	return out, nil  
}  
  
// ScanImage OCR 1 file ảnh (png/jpg/tiff/bmp/gif).  
// Crop/region ghi vào tmp trên USB — KHÔNG ghi cạnh file gốc của user.  
func ScanImage(ctx context.Context, path string, opt Options) ([]OCRText, error) {  
	if !Available() {  
		return nil, fmt.Errorf("OCR_UNAVAILABLE")  
	}  
	if opt.TimeoutSec <= 0 {  
		opt.TimeoutSec = 60  
	}  
	ctx, cancel := context.WithTimeout(ctx, time.Duration(opt.TimeoutSec)*time.Second)  
	defer cancel()  
  
	tmp, err := os.MkdirTemp(opt.TempDir, "deep-img-*")  
	if err != nil {  
		return nil, err  
	}  
	defer os.RemoveAll(tmp)  
	return ocrImage(ctx, path, tmp, opt)  
}  
  
// renderPages trả list trang cần render theo scan_scope (spec §3.1):  
//   - first_page: trang 1  
//   - header_footer: trang 1 + trang cuối  
//   - full: 1..maxPages  
func renderPages(pdfPath string, opt Options) []int {  
	max := opt.MaxPages  
	if max <= 0 {  
		max = 20  
	}  
	switch opt.ScanScope {  
	case "first_page":  
		return []int{1}  
	case "header_footer":  
		total := pdfNumPages(pdfPath)  
		if total <= 1 {  
			return []int{1}  
		}  
		return []int{1, total}  
	default: // full  
		total := pdfNumPages(pdfPath)  
		if total <= 0 || total > max {  
			total = max  
		}  
		pages := make([]int, total)  
		for i := range pages {  
			pages[i] = i + 1  
		}  
		return pages  
	}  
}  
  
// pdfNumPages lấy tổng số trang qua pdfinfo (poppler); fail -> 0.  
func pdfNumPages(pdfPath string) int {  
	cmd := exec.Command(binPath("pdfinfo"), pdfPath)  
	out, err := cmd.Output()  
	if err != nil {  
		return 0  
	}  
	for _, line := range strings.Split(string(out), "\n") {  
		if strings.HasPrefix(line, "Pages:") {  
			var n int  
			if _, err := fmt.Sscanf(strings.TrimSpace(line[6:]), "%d", &n); err == nil {  
				return n  
			}  
		}  
	}  
	return 0  
}  
  
// renderPage gọi pdftoppm render 1 trang -> PNG, DPI 150 grayscale.  
// pdftoppm zero-pad số trang theo tổng trang -> glob thay vì ghép tên cứng.  
func renderPage(ctx context.Context, pdfPath string, page int, tmp string) (string, error) {  
	out := filepath.Join(tmp, fmt.Sprintf("p%d", page))  
	args := []string{  
		"-f", fmt.Sprint(page), "-l", fmt.Sprint(page),  
		"-r", "150", "-gray", "-png",  
		"-singlefile",  
		pdfPath, out,  
	}  
	if err := run(ctx, binPath("pdftoppm"), args...); err != nil {  
		return "", err  
	}  
	// -singlefile -> output là <out>.png không có số trang  
	png := out + ".png"  
	if _, err := os.Stat(png); err == nil {  
		return png, nil  
	}  
	// fallback: glob nếu version pdftoppm vẫn thêm suffix  
	matches, _ := filepath.Glob(out + "-*.png")  
	if len(matches) > 0 {  
		return matches[0], nil  
	}  
	return "", fmt.Errorf("EXTRACT_FAILED: pdftoppm không sinh output")  
}  
  
// ocrImage: LUÔN OCR strip header (top 15%) + footer (bottom 10%),  
// sau đó FindStampRegions -> OCR region ngoài strip, cuối cùng body.  
// Mọi file crop ghi vào tmpDir (USB), không ghi cạnh ảnh gốc.  
func ocrImage(ctx context.Context, imgPath, tmpDir string, opt Options) ([]OCRText, error) {  
	img, err := decodeImage(imgPath)  
	if err != nil {  
		return nil, err  
	}  
	b := img.Bounds()  
	w, h := b.Dx(), b.Dy()  
	if opt.MaxRenderMP > 0 && w*h > opt.MaxRenderMP*1_000_000 {  
		return nil, fmt.Errorf("EXTRACT_FAILED: render quá lớn")  
	}  
  
	var out []OCRText  
	// strip header + footer — luôn chạy, không phụ thuộc detect màu  
	for i, r := range [][2]int{{0, h * 15 / 100}, {h * 90 / 100, h}} {  
		crop := filepath.Join(tmpDir, fmt.Sprintf("strip_%d.png", i))  
		if err := saveCrop(img, r[0], r[1], crop); err != nil {  
			continue  
		}  
		if t, err := ocr(ctx, crop); err == nil && strings.TrimSpace(t) != "" {  
			out = append(out, OCRText{Source: "strip", Text: t})  
		}  
	}  
	// stamp regions ngoài strip  
	for i, reg := range FindStampRegions(img) {  
		crop := filepath.Join(tmpDir, fmt.Sprintf("reg_%d.png", i))  
		if err := saveRegion(img, reg, crop); err != nil {  
			continue  
		}  
		if t, err := ocr(ctx, crop); err == nil && strings.TrimSpace(t) != "" {  
			out = append(out, OCRText{Source: "region", Text: t})  
		}  
	}  
	// body (chỉ khi full scope)  
	if opt.ScanScope == "full" {  
		if t, err := ocr(ctx, imgPath); err == nil && strings.TrimSpace(t) != "" {  
			out = append(out, OCRText{Source: "body", Text: t})  
		}  
	}  
	return out, nil  
}  
  
// ocr gọi tesseract: stdin=PNG, stdout=text.  
func ocr(ctx context.Context, pngPath string) (string, error) {  
	f, err := os.Open(pngPath)  
	if err != nil {  
		return "", err  
	}  
	defer f.Close()  
	cmd := exec.CommandContext(ctx, binPath("tesseract"), "stdin", "stdout", "-l", "vie")  
	cmd.Stdin = f  
	var sb strings.Builder  
	cmd.Stdout = &sb  
	if err := cmd.Run(); err != nil {  
		return "", fmt.Errorf("OCR_FAILED: %w", err)  
	}  
	return sb.String(), nil  
}  
  
func run(ctx context.Context, name string, args ...string) error {  
	cmd := exec.CommandContext(ctx, name, args...)  
	cmd.Stdout = io.Discard  
	cmd.Stderr = io.Discard  
	return cmd.Run()  
}  
  
func decodeImage(path string) (image.Image, error) {  
	f, err := os.Open(path)  
	if err != nil {  
		return nil, err  
	}  
	defer f.Close()  
	img, _, err := image.Decode(f)  
	return img, err  
}  
