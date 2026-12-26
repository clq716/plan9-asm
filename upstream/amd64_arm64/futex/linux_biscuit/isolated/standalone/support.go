package target

// hackmode is a zero-valued placeholder for the biscuit amd64 body branch.
// It stays zero, so the real syscall path runs.
var hackmode uintptr

// hack_futex is the unreachable static jump target in the biscuit amd64 body.
func hack_futex() {}

// Linux kernel timespec layout (16 bytes).
type timespec struct {
	Sec  int64
	Nsec int64
}
