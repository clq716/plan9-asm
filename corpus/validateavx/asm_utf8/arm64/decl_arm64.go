package utf8

// validateSVE returns 3 if p is ASCII only (also if it is empty), 1 if it is
// valid UTF-8 with other characters, and 0 if it is not valid UTF-8. It reads
// only p and accepts every length; the amd64 original reads before p if p is
// shorter than 32 bytes. It needs a CPU with SVE.
//
//go:noescape
func validateSVE(p []byte) byte
