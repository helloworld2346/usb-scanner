package history  
  
import (  
	"crypto/sha256"  
	"encoding/hex"  
	"encoding/json"  
	"os"  
	"path/filepath"  
	"sort"  
	"strings"  
)  
  
// Checkpoint lưu path+mtime + hash config để invalidate khi config đổi.  
type Checkpoint struct {  
	ConfigHash string           `json:"config_hash"`  
	Files      map[string]int64 `json:"files"` // abs path -> mtime unix  
}  
  
// ConfigHash hash các field ảnh hưởng kết quả scan.  
func ConfigHash(parts ...string) string {  
	sort.Strings(parts)  
	h := sha256.Sum256([]byte(strings.Join(parts, "|")))  
	return hex.EncodeToString(h[:])[:16]  
}  
  
func Load(path string) *Checkpoint {  
	data, err := os.ReadFile(path)  
	if err != nil {  
		return &Checkpoint{Files: map[string]int64{}}  
	}  
	var cp Checkpoint  
	if json.Unmarshal(data, &cp) != nil || cp.Files == nil {  
		return &Checkpoint{Files: map[string]int64{}}  
	}  
	return &cp  
}  
  
// ValidFor trả map Seen cho WalkOptions nếu config hash khớp; không khớp -> nil (quét lại hết).  
func (c *Checkpoint) ValidFor(hash string) map[string]int64 {  
	if c.ConfigHash != hash {  
		return nil  
	}  
	return c.Files  
}  
  
func (c *Checkpoint) Save(path string) error {  
	os.MkdirAll(filepath.Dir(path), 0o755)  
	data, err := json.Marshal(c)  
	if err != nil {  
		return err  
	}  
	return os.WriteFile(path, data, 0o644)  
}  
