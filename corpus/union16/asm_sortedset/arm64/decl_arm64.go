package sortedset

// union16 merges the ascending 16-byte items of a and b into dst until one input
// is used up; an item at the head of both is written once. It returns the bytes
// read from a, read from b and written to dst. The rest of the other input is
// not copied.
//
// Items compare like bytes.Compare. len(a) and len(b) must be multiples of 16, dst
// needs room for the result (at most len(a)+len(b)). It may overlap a if it starts at
// least len(b) bytes before it, and b if it starts at least len(a) bytes before it, so
// two sets behind a gap can be merged in place. Any other overlap may give wrong
// results.
//
//go:noescape
func union16(dst []byte, a []byte, b []byte) (i int, j int, k int)
