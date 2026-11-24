package pdf  
  
import (  
	"bytes"  
	"errors"  
	"io"  
	"os"  
  
	"github.com/ledongthuc/pdf"  
)  
  
// ErrEncrypted map error code PDF_ENCRYPTED.  
var ErrEncrypted = errors.New("PDF_ENCRYPTED")  
  
// IsEncrypted raw stream scan token /Encrypt trước khi parse.  
func IsEncrypted(path string) bool {  
	f, err := os.Open(path)  
	if err != nil {  
		return false  
	}  
	defer f.Close()  
	data, err := io.ReadAll(io.LimitReader(f, 1<<20)) // đọc 1MB đầu đủ trailer hầu hết file  
	if err != nil {  
		return false  
	}  
	if bytes.Contains(data, []byte("/Encrypt")) {  
		return true  
	}  
	// /Encrypt thường nằm trailer cuối file — đọc thêm 1MB cuối  
	if st, err := f.Stat(); err == nil && st.Size() > 1<<20 {  
		if _, err := f.Seek(-1<<20, io.SeekEnd); err == nil {  
			if tail, err := io.ReadAll(f); err == nil {  
				return bytes.Contains(tail, []byte("/Encrypt"))  
			}  
		}  
	}  
	return false  
}  
  
// Extract lấy text layer theo scanScope: "first_page" | "header_footer" | "full".  
// header_footer ở phase 1 = trang 1 + trang cuối (giống deep queue).  
func Extract(path, scanScope string) (string, error) {  
	f, r, err := pdf.Open(path)  
	if err != nil {  
		return "", err  
	}  
	defer f.Close()  
  
	total := r.NumPage()  
	pages := scopePages(total, scanScope)  
  
	var buf bytes.Buffer  
	for _, p := range pages {  
		if p < 1 || p > total {  
			continue  
		}  
		pg := r.Page(p)  
		if pg.V.IsNull() {  
			continue  
		}  
		text, err := pg.GetPlainText(nil)  
		if err != nil {  
			continue  
		}  
		buf.WriteString(text)  
		buf.WriteByte('\n')  
	}  
	return buf.String(), nil  
}  
  
func scopePages(total int, scope string) []int {  
	switch scope {  
	case "first_page":  
		return []int{1}  
	case "header_footer":  
		if total <= 1 {  
			return []int{1}  
		}  
		return []int{1, total}  
	default: // full  
		pages := make([]int, total)  
		for i := range pages {  
			pages[i] = i + 1  
		}  
		return pages  
	}  
}  
