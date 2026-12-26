package bisa

// stackt mirrors the Linux kernel stack_t consumed by sigaltstack (24 bytes).
type stackt struct {
	ss_sp    uintptr
	ss_flags int32
	pad      int32
	ss_size  uintptr
}

// hackmode and hack_sigaltstack satisfy the biscuit amd64 body branch.
// hackmode stays zero so the real syscall path is taken.
var hackmode uintptr

func hack_sigaltstack(new, old *stackt) {}
