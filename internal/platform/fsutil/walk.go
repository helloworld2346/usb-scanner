package fsutil

import (
	"context"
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
	IncludeTemp   bool // false -> bỏ file ~$*, *.tmp, *.bak
	SkipPaths     []string
	MaxFileSize   int64            // bytes; 0 = không giới hạn
	Seen          map[string]int64 // checkpoint path -> mtime; nil = quét hết
}

// DefaultSkipDirs thư mục hệ thống/rác — bỏ qua hoàn toàn khi walk,
// kể cả khi nằm trong ổ được chọn. Port từ bản cũ.
var DefaultSkipDirs = map[string]bool{
	"$recycle.bin":              true,
	"system volume information": true,
	"windows":                   true,
	"program files":             true,
	"program files (x86)":       true,
	"programdata":               true,
	"recovery":                  true,
	"msocache":                  true,
	"perflogs":                  true,
	"intel":                     true,
	"appdata":                   true,
	"node_modules":              true,
	".git":                      true,
	".svn":                      true,
	"__macosx":                  true,
	".spotlight-v100":           true,
	".trashes":                  true,
	".fseventsd":                true,
	".documentrevisions-v100":   true,
	".temporaryitems":           true,
	"library":                   true, // macOS system
	"system":                    true, // macOS /System
	"private":                   true, // macOS /private
	"dev":                       true,
	"proc":                      true,
	"sys":                       true,
	"run":                       true,
	"snap":                      true,
}

// Walk duyệt roots, gom kết quả vào slice (giữ để tương thích).
func Walk(roots []string, opt WalkOptions, onErr func(path, code string)) ([]FileInfo, error) {
	var out []FileInfo
	err := WalkStream(context.Background(), roots, opt, func(fi FileInfo) {
		out = append(out, fi)
	}, onErr)
	return out, err
}

// WalkStream giống Walk nhưng gọi onFile ngay khi gặp file — cho phép
// pipeline scan song song với walk, không chờ duyệt hết ổ.
// ctx cancel -> dừng walk sớm.
func WalkStream(ctx context.Context, roots []string, opt WalkOptions, onFile func(FileInfo), onErr func(path, code string)) error {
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
		return filepath.WalkDir(real, func(path string, d fs.DirEntry, err error) error {
			if ctx.Err() != nil {
				return ctx.Err() // cancel -> dừng walk
			}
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
			if d.IsDir() {
				// skip thư mục hệ thống/rác — case-insensitive
				if DefaultSkipDirs[strings.ToLower(name)] {
					return filepath.SkipDir
				}
			}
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
			onFile(FileInfo{Path: abs, Size: info.Size(), ModTime: mtime, Ext: ext})
			return nil
		})
	}

	for _, r := range roots {
		if ctx.Err() != nil {
			break
		}
		if err := walkDir(r); err != nil && !errors.Is(err, ctx.Err()) && onErr != nil {
			onErr(r, walkErrorCode(err))
		}
	}
	return nil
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
