package history  
  
import (  
	"path/filepath"  
	"testing"  
)  
  
func TestCheckpointInvalidate(t *testing.T) {  
	p := filepath.Join(t.TempDir(), "checkpoint.json")  
	cp := &Checkpoint{ConfigHash: "abc", Files: map[string]int64{"/a": 1}}  
	if err := cp.Save(p); err != nil {  
		t.Fatal(err)  
	}  
	got := Load(p)  
	if got.ValidFor("abc") == nil {  
		t.Fatal("hash khớp phải trả Seen map")  
	}  
	if got.ValidFor("xyz") != nil {  
		t.Fatal("hash đổi phải invalidate")  
	}  
}  
