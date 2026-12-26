package curve25519

// cswap exchanges the two field-element pairs at inout, bytes 0..79 and bytes
// 80..159, if v == 1 and leaves them if v == 0, in constant time; it always
// rewrites all 160 bytes. inout is declared *[5]uint64 as in the original but
// must point to four elements, [4][5]uint64. Like the amd64 code, other values
// of v exchange the bits set in -v.
//
//go:noescape
func cswap(inout *[5]uint64, v uint64)
