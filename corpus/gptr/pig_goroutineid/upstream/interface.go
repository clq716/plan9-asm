//go:build gc && (linux || darwin) && (amd64 || arm64)

package goroutineid

// gptr returns the address of the calling goroutine's runtime record (goroutineid_amd64.s, goroutineid_arm64.s).
func gptr() uintptr
