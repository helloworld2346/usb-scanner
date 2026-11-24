package deep  
  
import (  
	"context"  
	"fmt"  
	"image"  
	"io"  
	"os"  
	"os/exec"  
	"path/filepath"  
	"strings"  
	"time"  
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
  
	pages := renderPages(opt)  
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
		texts, err := ocrImage(ctx, img, opt)  
		if err == nil {  
			out = append(out, texts...)  
		}  
	}  
	return out, nil  
}  
  
// ScanImage OCR 1 file ảnh (png/jpg/tiff/bmp/gif).  
func ScanImage(ctx context.Context, path string, opt Options) ([]OCRText, error) {  
	if !Available() {  
		return nil, fmt.Errorf("OCR_UNAVAILABLE")  
	}  
	ctx, cancel := context.WithTimeout(ctx, time.Duration(opt.TimeoutSec)*time.Second)  
	defer cancel()  
	return ocrImage(ctx, path, opt)  
}  
  
// renderPages trả list trang cần render theo scan_scope.  
// "first_page" -> trang 1; "header_footer"/"full" -> pdftoppm -f 1 -l maxPages  
// (trang cuối xử lý bằng -l khi biết total; đơn giản: render 1..maxPages).  
func renderPages(opt Options) []int {  
	max := opt.MaxPages  
	if max <= 0 {  
		max = 20  
	}  
	switch opt.ScanScope {  
	case "first_page":  
		return []int{1}  
	default:  
		pages := make([]int, max)  
		for i := range pages {  
			pages[i] = i + 1  
		}  
		return pages  
	}  
}  
  
// renderPage gọi pdftoppm render 1 trang -> PNG, DPI 150 grayscale.  
func renderPage(ctx context.Context, pdfPath string, page int, tmp string) (string, error) {  
	out := filepath.Join(tmp, fmt.Sprintf("p%d", page))  
	args := []string{  
		"-f", fmt.Sprint(page), "-l", fmt.Sprint(page),  
		"-r", "150", "-gray", "-png",  
		pdfPath, out,  
	}  
	if err := run(ctx, binPath("pdftoppm"), args...); err != nil {  
		return "", err  
	}  
	return out + fmt.Sprintf("-%d.png", page), nil  
}  
  
// ocrImage: LUÔN OCR strip header (top 15%) + footer (bottom 10%),  
// sau đó FindStampRegions -> OCR region ngoài strip, cuối cùng body.  
func ocrImage(ctx context.Context, imgPath string, opt Options) ([]OCRText, error) {  
	img, err := decodeImage(imgPath)  
	if err != nil {  
		return nil, err  
	}  
	b := img.Bounds()  
	w, h := b.Dx(), b.Dy()  
	if w*h > opt.MaxRenderMP*1_000_000 && opt.MaxRenderMP > 0 {  
		return nil, fmt.Errorf("EXTRACT_FAILED: render quá lớn")  
	}  
  
	var out []OCRText  
	// strip header + footer — luôn chạy, không phụ thuộc detect màu  
	for _, r := range [][2]int{{0, h * 15 / 100}, {h * 90 / 100, h}} {  
		crop := filepath.Join(filepath.Dir(imgPath), fmt.Sprintf("strip_%d.png", r[0]))  
		if err := saveCrop(img, r[0], r[1], crop); err != nil {  
			continue  
		}  
		if t, err := ocr(ctx, crop); err == nil && strings.TrimSpace(t) != "" {  
			out = append(out, OCRText{Source: "strip", Text: t})  
		}  
	}  
	// stamp regions ngoài strip  
	for _, reg := range FindStampRegions(img) {  
		crop := filepath.Join(filepath.Dir(imgPath), fmt.Sprintf("reg_%d_%d.png", reg.Min.Y, reg.Max.Y))  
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
