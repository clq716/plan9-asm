package tasa

// stackt mirrors the Linux kernel stack_t consumed by sigaltstack (24 bytes).
type stackt struct {
	ss_sp    uintptr
	ss_flags int32
	pad      int32
	ss_size  uintptr
}
