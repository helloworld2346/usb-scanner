//go:build windows

package drive

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

func list() []Drive {
	var out []Drive
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	getVolumeInformation := kernel32.NewProc("GetVolumeInformationW")
	getDriveType := kernel32.NewProc("GetDriveTypeW")

	for c := 'A'; c <= 'Z'; c++ {
		p := string(c) + `:\`
		if _, err := os.Stat(p); err != nil {
			continue
		}
		d := Drive{Path: p}

		root, _ := syscall.UTF16PtrFromString(p)
		dt, _, _ := getDriveType.Call(uintptr(unsafe.Pointer(root)))
		if dt == 2 || dt == 3 { // DRIVE_REMOVABLE | DRIVE_FIXED
			var volName [256]uint16
			r, _, _ := getVolumeInformation.Call(
				uintptr(unsafe.Pointer(root)),
				uintptr(unsafe.Pointer(&volName[0])),
				uintptr(len(volName)),
				0, 0, 0, 0, 0)
			if r != 0 {
				d.Label = strings.TrimRight(syscall.UTF16ToString(volName[:]), "\x00")
			}
		}
		out = append(out, d)
	}
	return out
}

// IsRemovable báo path có nằm trên ổ removable (USB) không.
func IsRemovable(path string) bool {
	root := filepath.VolumeName(path) + `\`
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	getDriveType := kernel32.NewProc("GetDriveTypeW")
	r, _ := syscall.UTF16PtrFromString(root)
	dt, _, _ := getDriveType.Call(uintptr(unsafe.Pointer(r)))
	return dt == 2 // DRIVE_REMOVABLE
}
