package bisa

type stackt struct {
	ss_sp    uintptr
	ss_flags int32
	pad      int32
	ss_size  uintptr
}

//go:noescape
func sigaltstack(new, old *stackt)
