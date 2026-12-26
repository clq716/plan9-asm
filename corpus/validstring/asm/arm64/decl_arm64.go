package ascii

// ValidString reports whether s contains only ASCII characters, that is no byte of
// 0x80 or more. The empty string is valid.
// It reads only the bytes of s. It needs a CPU with SVE.
//
//go:noescape
func ValidString(s string) bool
