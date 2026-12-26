package csidh

// fp is an element of the CSIDH-512 field, eight words, least significant first.
type fp [8]uint64

// mul512 sets a = b*c mod 2^512; the ninth word of the product is dropped. a may be b.
// The running time does not depend on the values.
//
//go:noescape
func mul512(a, b *fp, c uint64)
