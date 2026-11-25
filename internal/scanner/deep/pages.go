package deep  
  
import (  
	"fmt"  
	"os/exec"  
	"strings"  
  
	"github.com/ledongthuc/pdf"  
)  
  
// pdfNumPages lấy tổng số trang: pdfinfo (poppler) trước,  
// fallback ledongthuc/pdf NumPage khi pdfinfo fail.  
func pdfNumPages(pdfPath string) int {  
	if n := pdfInfoPages(pdfPath); n > 0 {  
		return n  
	}  
	f, r, err := pdf.Open(pdfPath)  
	if err != nil {  
		return 0  
	}  
	defer f.Close()  
	return r.NumPage()  
}  
  
func pdfInfoPages(pdfPath string) int {  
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