package ascii

// EqualFoldString reports whether a and b have the same length and are equal
// after mapping A-Z to a-z. All other bytes, also those of 0x80 and more, must
// match exactly; this differs from strings.EqualFold for text that is not ASCII.
// It reads only the bytes of the strings. It needs a CPU with SVE.
//
//go:noescape
func EqualFoldString(a string, b string) bool
