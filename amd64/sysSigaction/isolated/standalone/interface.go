//go:build linux && amd64

package runtime

// sigactiont mirrors the Linux kernel rt_sigaction struct (4 uint64 fields).
type sigactiont struct {
	handler  uintptr
	flags    uint64
	restorer uintptr
	mask     uint64
}

//go:noescape
func sysSigaction(sig uintptr, new, old *sigactiont, size uintptr) int32
