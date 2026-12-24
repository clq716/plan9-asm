//go:build linux && amd64

package target

// hackmode is a zero-valued placeholder for the biscuit amd64 body branch.
// It stays zero, so the real syscall path runs.
var hackmode uintptr

// hack_munmap is the unreachable static jump target in the biscuit amd64 body.
func hack_munmap() {}
