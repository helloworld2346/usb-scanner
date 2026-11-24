package deep  
  
import "os/exec"  
  
func Available() bool {  
	_, e1 := exec.LookPath("tesseract")  
	_, e2 := exec.LookPath("pdftoppm")  
	return e1 == nil && e2 == nil  
}  
