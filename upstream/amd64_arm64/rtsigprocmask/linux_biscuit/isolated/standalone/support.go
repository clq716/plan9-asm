package target

// hackmode is a zero-valued placeholder for the biscuit amd64 body branch.
// It stays zero, so the real syscall path runs.
var hackmode uintptr

// Linux kernel sigset_t is 8 bytes on amd64 and arm64.
type sigset uint64
