package ascii

// ValidPrintString reports whether s contains only printable ASCII characters, that is
// bytes from 0x20 to 0x7e. The empty string is valid.
// It reads only the bytes of s. It needs a CPU with SVE.
//
//go:noescape
func ValidPrintString(s string) bool
