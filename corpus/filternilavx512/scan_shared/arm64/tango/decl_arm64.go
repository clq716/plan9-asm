package scan

// FilterNilSVE moves the non-zero words of the n words at bufp to the front, in
// their original order, and returns their number. The content of the words from
// that number up to n is unspecified afterwards; words from n on are not touched.
// n <= 0 returns 0. It needs a CPU with SVE.
//
//go:noescape
func FilterNilSVE(bufp *uintptr, n int32) int32
