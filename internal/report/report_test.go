package report  
  
import (  
	"os"  
	"path/filepath"  
	"testing"  
  
	"usb-secret-scanner/internal/scanner/engine"  
)  
  
func TestWriteFormats(t *testing.T) {  
	dir := t.TempDir()  
	fs := []engine.Finding{{Path: "/a.docx", Case: "TUYET_MAT", MarkerType: "text", Score: 40, MatchedRules: "r1", SHA256: "x"}}  
	for _, format := range []string{"xlsx", "csv", "json"} {  
		p, err := Write(dir, format, "audit", fs)  
		if err != nil {  
			t.Fatalf("%s: %v", format, err)  
		}  
		if st, err := os.Stat(p); err != nil || st.Size() == 0 {  
			t.Fatalf("%s: file rỗng", format)  
		}  
		if filepath.Dir(p) != dir {  
			t.Fatal("report phải ghi vào outDir (USB)")  
		}  
	}  
}  
