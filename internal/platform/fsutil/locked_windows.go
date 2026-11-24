package fsutil  
  
import (  
	"errors"  
	"io/fs"  
	"syscall"  
)  
  
// IsLocked trả true khi file bị lock bởi process khác (Windows):  
// ERROR_SHARING_VIOLATION (32) hoặc ERROR_LOCK_VIOLATION (33), hoặc permission denied.  
func IsLocked(err error) bool {  
	return errors.Is(err, fs.ErrPermission) ||  
		errors.Is(err, syscall.Errno(32)) || // ERROR_SHARING_VIOLATION  
		errors.Is(err, syscall.Errno(33))    // ERROR_LOCK_VIOLATION  
}  
