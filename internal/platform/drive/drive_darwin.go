package drive  
  
import (  
	"os"  
	"path/filepath"  
)  
  
// List trả các mount point thật trong /Volumes (resolve symlink).  
func List() []string {  
	entries, err := os.ReadDir("/Volumes")  
	if err != nil {  
		return []string{"/"}  
	}  
	var out []string  
	for _, e := range entries {  
		p := filepath.Join("/Volumes", e.Name())  
		real, err := filepath.EvalSymlinks(p)  
		if err != nil {  
			continue  
		}  
		if info, err := os.Stat(real); err == nil && info.IsDir() {  
			out = append(out, p) // giữ path /Volumes/X cho dễ đọc  
		}  
	}  
	if len(out) == 0 {  
		out = []string{"/"}  
	}  
	return out  
}  