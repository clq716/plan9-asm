package target

type sigactiont struct {
	Handler  uintptr
	Flags    uint64
	Restorer uintptr
	Mask     uint64
}

//go:noescape
func rt_sigaction(sig uintptr, new, old *sigactiont, size uintptr) int32
