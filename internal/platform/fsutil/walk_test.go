package fsutil  
  
import (  
	"os"  
	"path/filepath"  
	"testing"  
)  
  
func TestWalkFilter(t *testing.T) {  
	dir := t.TempDir()  
	os.WriteFile(filepath.Join(dir, "a.docx"), []byte("x"), 0o644)  
	os.WriteFile(filepath.Join(dir, "b.txt"), []byte("x"), 0o644)  
	os.WriteFile(filepath.Join(dir, ".hidden.docx"), []byte("x"), 0o644)  
	os.WriteFile(filepath.Join(dir, "~$lock.docx"), []byte("x"), 0o644)  
  
	files, err := Walk([]string{dir}, WalkOptions{  
		Extensions:  []string{"docx"},  
		IncludeTemp: false,  
	}, nil)  
	if err != nil {  
		t.Fatal(err)  
	}  
	if len(files) != 1 || filepath.Base(files[0].Path) != "a.docx" {  
		t.Fatalf("got %+v", files)  
	}  
}  
  
func TestWalkAlwaysSkipsOfficeLockFiles(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "~$lock.docx"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(dir, "document.docx"), []byte("x"), 0o644)

	files, err := Walk([]string{dir}, WalkOptions{
		Extensions:  []string{"docx"},
		IncludeTemp: true,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || filepath.Base(files[0].Path) != "document.docx" {
		t.Fatalf("got %+v", files)
	}
}

func TestWalkCheckpoint(t *testing.T) {  
	dir := t.TempDir()  
	p := filepath.Join(dir, "a.docx")  
	os.WriteFile(p, []byte("x"), 0o644)  
	st, _ := os.Stat(p)  
  
	files, _ := Walk([]string{dir}, WalkOptions{  
		Seen: map[string]int64{p: st.ModTime().Unix()},  
	}, nil)  
	if len(files) != 0 {  
		t.Fatal("checkpoint không skip file cũ")  
	}  
}  
