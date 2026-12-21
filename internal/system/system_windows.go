// Package system calls Windows libraries from the system directory only.
//
// Random and SHA256 use Windows CNG because Go's crypto packages link a 32 MiB
// scratch array for FIPS mode. The launcher never uses it, but it becomes
// resident when another process, such as an antivirus scanner, reads the image.
package system

import (
	"fmt"
	"syscall"
	"unsafe"
)

// DLL never searches the application folder, which may hold untrusted downloads.
func DLL(name string) *syscall.LazyDLL {
	var path [32768]uint16
	n, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetSystemDirectoryW").Call(uintptr(unsafe.Pointer(&path[0])), uintptr(len(path)))
	if n == 0 || n >= uintptr(len(path)) {
		return nil
	}
	return syscall.NewLazyDLL(syscall.UTF16ToString(path[:]) + "\\" + name)
}

var (
	bcrypt    = DLL("bcrypt.dll")
	genRandom = bcrypt.NewProc("BCryptGenRandom")
	hash      = bcrypt.NewProc("BCryptHash")
)

// Random fills b from the system-preferred generator. Like crypto/rand, it never
// returns weak or partial data.
func Random(b []byte) {
	if r, _, _ := genRandom.Call(0, uintptr(unsafe.Pointer(unsafe.SliceData(b))), uintptr(len(b)), 2); int32(r) < 0 {
		panic(fmt.Sprintf("Windows random generator failed: %#x", uint32(r)))
	}
}

// SHA256 uses the Windows 10 algorithm pseudo-handle. A failure must never be
// mistaken for a digest, because updates compare the result.
func SHA256(b []byte) (sum [32]byte) {
	const algorithm = 0x41
	if r, _, _ := hash.Call(algorithm, 0, 0, uintptr(unsafe.Pointer(unsafe.SliceData(b))), uintptr(len(b)), uintptr(unsafe.Pointer(&sum[0])), uintptr(len(sum))); r != 0 {
		panic(fmt.Sprintf("Windows SHA-256 failed: %#x", uint32(r)))
	}
	return sum
}
