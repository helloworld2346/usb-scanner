package fsutil  
  
import (  
	"errors"  
	"io/fs"  
)  
  
func IsLocked(err error) bool { return errors.Is(err, fs.ErrPermission) }  
