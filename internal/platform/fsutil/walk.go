package fsutil  
  
import (  
	"errors"
	"io/fs"  
	"os"  
	"path/filepath"  
	"strings"  
)  
  
// FileInfo 1 file cần scan, collect trong phase walk.  
type FileInfo struct {  
	Path    string  
	Size    int64  
	ModTime int64  
	Ext     string // lowercase, không có dấu chấm  
}  
  
type WalkOptions struct {  
	Extensions    []string // lowercase, không dấu chấm; rỗng = mọi file  
	IncludeHidden bool  
	IncludeTemp   bool   // false -> bỏ file ~$*, *.tmp, *.bak  
	SkipPaths     []string  
	MaxFileSize   int64 // bytes; 0 = không giới hạn  
	Seen          map[string]int64 // checkpoint path -> mtime; nil = quét hết  
}  
  
// Walk duyệt roots 1 lần, junction-safe qua EvalSymlinks, trả []FileInfo.  
// File locked/lỗi đọc -> gọi onErr(path, code) rồi skip, không dừng walk.
func Walk(roots []string, opt WalkOptions, onErr func(path, code string)) ([]FileInfo, error) {
	extSet := map[string]bool{}  
	for _, e := range opt.Extensions {  
		extSet[strings.ToLower(strings.TrimPrefix(e, "."))] = true  
	}  
	skipSet := map[string]bool{}  
	for _, p := range opt.SkipPaths {  
		if abs, err := filepath.Abs(p); err == nil {  
			skipSet[abs] = true  
		}  
	}  
	visited := map[string]bool{}  
	var out []FileInfo  
  
	var walkDir func(root string) error  
	walkDir = func(root string) error {  
		real, err := filepath.EvalSymlinks(root)  
		if err != nil {  
			real = root  
		}  
		if abs, err := filepath.Abs(real); err == nil {  
			if visited[abs] {  
				return nil // junction loop  
			}  
			visited[abs] = true  
		}  
		return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {  
			if err != nil {  
				if onErr != nil {  
					onErr(path, "ACCESS_DENIED")
				}  
				if d != nil && d.IsDir() {
					return fs.SkipDir
				}
				return nil
			}  
			abs, _ := filepath.Abs(path)  
			if skipSet[abs] {  
				if d.IsDir() {  
					return filepath.SkipDir  
				}  
				return nil  
			}  
			name := d.Name()  
			if strings.HasPrefix(name, "~$") {
				return nil
			}
			if !opt.IncludeHidden && strings.HasPrefix(name, ".") {  
				if d.IsDir() {  
					return filepath.SkipDir  
				}  
				return nil  
			}  
			if d.Type()&fs.ModeSymlink != 0 {
				if info, err := os.Stat(path); err == nil && info.IsDir() {
					if target, err := filepath.EvalSymlinks(path); err == nil {
						return walkDir(target)
					}
				}
				return nil
			}
			if d.IsDir() {
				return nil  
			}  
			if !opt.IncludeTemp && isTempFile(name) {  
				return nil  
			}  
			ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))  
			if len(extSet) > 0 && !extSet[ext] {  
				return nil  
			}  
			info, err := d.Info()  
			if err != nil {  
				if onErr != nil {  
					onErr(path, walkErrorCode(err))
				}  
				return nil  
			}  
			if opt.MaxFileSize > 0 && info.Size() > opt.MaxFileSize {  
				return nil  
			}  
			mtime := info.ModTime().Unix()  
			if opt.Seen != nil {  
				if old, ok := opt.Seen[abs]; ok && old == mtime {  
					return nil // checkpoint: file không đổi  
				}  
			}  
			out = append(out, FileInfo{Path: abs, Size: info.Size(), ModTime: mtime, Ext: ext})  
			return nil  
		})  
	}  
  
	for _, r := range roots {  
		if err := walkDir(r); err != nil && onErr != nil {  
			onErr(r, walkErrorCode(err))
		}  
	}  
	return out, nil  
}  
  
func walkErrorCode(err error) string {
	if errors.Is(err, fs.ErrPermission) {
		return "ACCESS_DENIED"
	}
	if IsLocked(err) {
		return "FILE_LOCKED"
	}
	return "EXTRACT_FAILED"
}

func isTempFile(name string) bool {  
	return strings.HasPrefix(name, "~$") ||  
		strings.HasSuffix(name, ".tmp") ||  
		strings.HasSuffix(name, ".bak") ||  
		strings.HasSuffix(name, "~")  
}  
  
// Open mở file để đọc; phân loại lỗi locked.  
func Open(path string) (*os.File, error) {  
	return os.Open(path)  
}  
