package deep  
  
import "os/exec"  
  
func toolsDir() string { return "" }  
  
// Available trên macOS: check PATH (brew tesseract + poppler).  
func Available() bool {  
	_, e1 := exec.LookPath("tesseract")  
	_, e2 := exec.LookPath("pdftoppm")  
	return e1 == nil && e2 == nil  
}  
  
func ensureTools(string) error { return nil } // macOS dùng PATH  
  
func binPath(name string) string { return name }  
