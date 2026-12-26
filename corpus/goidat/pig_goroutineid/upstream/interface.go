//go:build gc && (linux || darwin) && (amd64 || arm64)

package goroutineid

// goidAt returns the word at offset in the calling goroutine's runtime record (goroutineid_amd64.s, goroutineid_arm64.s). An
// offset beyond the record reads memory that is not the record's, so only the proof's scan and the offset it proves reach it.
func goidAt(offset uintptr) uint64
