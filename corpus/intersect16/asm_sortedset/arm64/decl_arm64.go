package sortedset

// intersect16 writes the 16-byte items that occur in both ascending sequences a
// and b to dst and returns the number of bytes written.
//
// Items compare like bytes.Compare. len(a) and len(b) must be multiples of 16
// and dst needs room for the shorter one. Neither is checked, and with other
// lengths memory behind the slices may be read and written. dst may be a or b or
// begin before them, also if it overlaps them. Only the result is written.
//
//go:noescape
func intersect16(dst []byte, a []byte, b []byte) int
