//go:build linux

package runtime

// sigactiont is the sigaction structure of the Linux kernel.
type sigactiont struct {
	handler  uintptr
	flags    uint64
	restorer uintptr
	mask     uint64
}

// sysSigaction calls Linux rt_sigaction and returns 0 or -errno. new and old may
// be nil. size is the size of the signal mask and must be 8. A handler needs no
// restorer on arm64, unlike on amd64. The change is made behind the back of the Go
// runtime, which has handlers of its own for almost all signals.
//
//go:noescape
func sysSigaction(sig uintptr, new, old *sigactiont, size uintptr) int32
