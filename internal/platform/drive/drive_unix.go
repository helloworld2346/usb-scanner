//go:build !windows

package drive

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

func list() []Drive {
	out := []Drive{{Path: "/"}}
	for _, base := range []string{"/Volumes", "/media", "/mnt"} {
		entries, err := os.ReadDir(base)
		if err != nil {
			continue
		}
		for _, e := range entries {
			p := filepath.Join(base, e.Name())
			// os.Stat follow symlink — "Macintosh HD" là symlink tới "/"
			info, err := os.Stat(p)
			if err != nil || !info.IsDir() {
				continue
			}
			// Bỏ volume hệ thống/DMG (flag MNT_DONTBROWSE)
			if isSystemVolume(p) {
				continue
			}
			out = append(out, Drive{Path: p, Label: e.Name()})
		}
	}
	return out
}

// isSystemVolume loại các volume ẩn khỏi Finder: DMG mount, snapshot,
// recovery — chúng có flag MNT_DONTBROWSE.
func isSystemVolume(path string) bool {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return true // không stat được thì bỏ luôn
	}
	const mntDontBrowse = 0x00100000 // MNT_DONTBROWSE trên macOS
	return st.Flags&mntDontBrowse != 0
}

// IsRemovable trên unix: coi /Volumes, /media, /mnt là removable.
func IsRemovable(path string) bool {
	for _, base := range []string{"/Volumes/", "/media/", "/mnt/"} {
		if strings.HasPrefix(path, base) {
			return true
		}
	}
	return false
}
