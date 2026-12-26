package target

// hackmode is a zero-valued placeholder for the biscuit amd64 body branch.
// It stays zero, so the real syscall path runs.
var hackmode uintptr

// Linux kernel struct sigaction (32 bytes on amd64 and arm64):
// handler@0, flags@8, restorer@16, mask@24.
type sigactiont struct {
	Handler  uintptr
	Flags    uint64
	Restorer uintptr
	Mask     uint64
}
