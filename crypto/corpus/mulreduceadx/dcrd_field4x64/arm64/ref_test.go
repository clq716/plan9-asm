//go:build arm64 || plan9_record

// Origin: portReduce from decred/dcrd, dcrec/secp256k1/field4x64/element_generic.go (ISC).

package field4x64

import (
	"math/big"
	"math/bits"
	"math/rand/v2"
)

const portC = 0x1000003D1

var portP = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(portC))

func portBig(w [4]uint64) *big.Int {
	v := new(big.Int)
	for i := len(w) - 1; i >= 0; i-- {
		v.Lsh(v, 64).Or(v, new(big.Int).SetUint64(w[i]))
	}
	return v
}

func portWords(v *big.Int) (w [4]uint64) {
	v = new(big.Int).Set(v)
	for i := range w {
		w[i] = v.Uint64()
		v.Rsh(v, 64)
	}
	return w
}

// Words that make carries run through the whole number.
var portLimbs = []uint64{0, 1, 2, portC - 1, portC, 1 << 32, 1 << 63, 1<<63 - 1, 1<<64 - portC - 1, 1<<64 - portC, 1<<64 - portC + 1, ^uint64(0) - 1, ^uint64(0)}

// portRandom returns a 256-bit number: random, with special words, or close to
// 0, p, 2^256 or p/2.
func portRandom(r *rand.Rand, kind int) (w [4]uint64) {
	switch kind {
	case 0:
		for i := range w {
			w[i] = r.Uint64()
		}
	case 1:
		for i := range w {
			w[i] = portLimbs[r.IntN(len(portLimbs))]
		}
	case 2:
		for i := range w {
			w[i] = r.Uint64()
			if r.IntN(2) == 0 {
				w[i] = portLimbs[r.IntN(len(portLimbs))]
			}
		}
	default:
		one := big.NewInt(1)
		base := []*big.Int{new(big.Int), portP, new(big.Int).Lsh(one, 256), new(big.Int).Rsh(portP, 1)}[r.IntN(4)]
		v := new(big.Int).Add(base, big.NewInt(r.Int64N(9)-4))
		w = portWords(v.Mod(v, new(big.Int).Lsh(one, 256)))
	}
	return w
}

// portResult returns results below p that make the last steps carry or borrow
// through every word: special words, or less than 2^256-p, which has a second
// representation below 2^256.
func portResult(r *rand.Rand, kind int) *big.Int {
	if kind == 0 {
		return big.NewInt(r.Int64N(portC + 20))
	}
	v := portBig(portRandom(r, kind))
	return v.Mod(v, portP)
}

// refMul is the definition.
func refMul(a, b [4]uint64) [4]uint64 {
	v := portBig(a)
	return portWords(v.Mul(v, portBig(b)).Mod(v, portP))
}

// portReduce is dcrd's reduce512 (ISC licence), written so that the compiler
// can inline everything.
func portReduce(r *[4]uint64, x0, x1, x2, x3, x4, x5, x6, x7 uint64) {
	h0, t0 := bits.Mul64(x4, portC)
	h1, t1 := bits.Mul64(x5, portC)
	h2, t2 := bits.Mul64(x6, portC)
	h3, t3 := bits.Mul64(x7, portC)
	t1, c := bits.Add64(t1, h0, 0)
	t2, c = bits.Add64(t2, h1, c)
	t3, c = bits.Add64(t3, h2, c)
	t4 := h3 + c
	t0, c = bits.Add64(t0, x0, 0)
	t1, c = bits.Add64(t1, x1, c)
	t2, c = bits.Add64(t2, x2, c)
	t3, c = bits.Add64(t3, x3, c)
	t4 += c
	h0, t4 = bits.Mul64(t4, portC)
	t0, c = bits.Add64(t0, t4, 0)
	t1, c = bits.Add64(t1, h0, c)
	t2, c = bits.Add64(t2, 0, c)
	t3, c = bits.Add64(t3, 0, c)
	s0, b := bits.Add64(t0, portC, 0)
	s1, b := bits.Add64(t1, 0, b)
	s2, b := bits.Add64(t2, 0, b)
	s3, b := bits.Add64(t3, 0, b)
	m := -(b | c)
	r[0] = t0 ^ (t0^s0)&m
	r[1] = t1 ^ (t1^s1)&m
	r[2] = t2 ^ (t2^s2)&m
	r[3] = t3 ^ (t3^s3)&m
}
