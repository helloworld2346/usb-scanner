package fsutil  
  
import "errors"  
  
func IsLocked(err error) bool { return errors.Is(err, err) } // TODO: Errno(32)  
