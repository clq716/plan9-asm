package p434

// Fp holds a 448-bit number in its first seven words, least significant first.
type Fp [12]uint64

// FpX2 holds an 896-bit number in its first 14 words.
type FpX2 [24]uint64

// P434p1 is p+1 for p = 2^216 * 3^137 - 1. The assembly reads its words 3 to 6.
var P434p1 = Fp{
	0x0000000000000000, 0x0000000000000000, 0x0000000000000000, 0xFDC1767AE3000000,
	0x7BC65C783158AEA3, 0x6CFC5FD681C52056, 0x0002341F27177344,
}

// rdcP434 sets z = x*2^-448 mod p (Montgomery reduction) for any 896-bit x: z = (x + m*p)/2^448 with
// 0 <= m < 2^448, truncated to seven words. The result is below 2p if x < p*2^448; it is not reduced further.
// Only the first seven words of z are written. Unlike one of the amd64 paths this version leaves x unchanged,
// and z may overlap x.
// The running time does not depend on the values.
//
//go:noescape
func rdcP434(z *Fp, x *FpX2)
