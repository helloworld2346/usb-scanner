package drive  
  
import (  
	"golang.org/x/sys/windows"  
)  
  
// List trả các ổ đĩa "C:\", "D:\", ... qua GetLogicalDrives.  
func List() []string {  
	mask, err := windows.GetLogicalDrives()  
	if err != nil {  
		return nil  
	}  
	var out []string  
	for i := 0; i < 26; i++ {  
		if mask&(1<<uint(i)) != 0 {  
			out = append(out, string(rune('A'+i))+":\\")  
		}  
	}  
	return out  
}  