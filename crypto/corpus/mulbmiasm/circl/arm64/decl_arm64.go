package csidh

// fp is an element of the CSIDH-512 field, eight words, least significant first.
type fp [8]uint64

// The assembly reads the modulus p and pNegInv[0] = -1/p mod 2^64.
var p = fp{
	0x1B81B90533C6C87B, 0xC2721BF457ACA835,
	0x516730CC1F0B4F25, 0xA7AAC6C567F35507,
	0x5AFBFCC69322C9CD, 0xB42D083AEDC88C42,
	0xFC8AB0D15E3E4C4A, 0x65B48E8F740F89BF,
}

var pNegInv = fp{0x66c1301f632e294d}

// mulAsm sets res = x*y*2^-512 mod p (Montgomery multiplication) without the final
// subtraction: res = (x*y + m*p)/2^512 with 0 <= m < 2^512, which is below 2p if x and y
// are below p. It is the same representative the amd64 version returns. x may be any
// 512-bit value, y must be below 2^512-p. res may alias x and y.
// The running time does not depend on the values.
//
//go:noescape
func mulAsm(res, x, y *fp)
