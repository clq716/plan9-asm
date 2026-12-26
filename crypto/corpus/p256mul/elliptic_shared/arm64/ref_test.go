//go:build arm64 || plan9_record

package elliptic

import (
	"math/big"
	"math/bits"
	"math/rand/v2"
)

var (
	portR  = new(big.Int).Lsh(big.NewInt(1), 256)
	portP  = portBig([]uint64{0xffffffffffffffff, 0x00000000ffffffff, 0, 0xffffffff00000001})
	portNP = func() *big.Int { // -p^-1 mod 2^256
		v := new(big.Int).ModInverse(portP, portR)
		return v.Sub(portR, v)
	}()
)

func portBig(w []uint64) *big.Int {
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

// refMontMul is Montgomery's reduction by the book: add the multiple of p that
// clears the low 256 bits, shift them out, subtract p once if possible.
func refMontMul(a, b []uint64) [4]uint64 {
	t := portBig(a)
	t.Mul(t, portBig(b))
	q := new(big.Int).Mul(t, portNP)
	q.Mod(q, portR)
	t.Add(t, q.Mul(q, portP)).Rsh(t, 256)
	if t.Cmp(portP) >= 0 {
		t.Sub(t, portP)
	}
	return portWords(t)
}

// Words that make carries run through the whole number.
var portLimbs = []uint64{0, 1, 2, 1<<32 - 1, 1 << 32, 1 << 63, 1<<63 - 1, 1<<64 - 1<<32, 1<<64 - 1<<32 + 1, ^uint64(0) - 1, ^uint64(0)}

// portRandom returns a 256-bit number: random, with special words, or close to
// a special number.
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
		base := []*big.Int{new(big.Int), portP, portR, new(big.Int).Sub(portR, portP), new(big.Int).Rsh(portP, 1)}[r.IntN(5)]
		v := new(big.Int).Add(base, big.NewInt(r.Int64N(9)-4))
		w = portWords(v.Mod(v, portR))
	}
	return w
}

// portReduced is portRandom for values below p.
func portReduced(r *rand.Rand, kind int) [4]uint64 {
	w := portRandom(r, kind)
	return portWords(new(big.Int).Mod(portBig(w[:]), portP))
}

// portMontRed is the fastest plain Go reduction of a 512-bit number for this prime.
func portMontRed(z []uint64, p0, p1, p2, p3, p4, p5, p6, p7 uint64) {
	step := func(m, a1, a2, a3 uint64) (uint64, uint64, uint64, uint64) {
		lo, b := bits.Sub64(m, m<<32, 0)
		hi, _ := bits.Sub64(m, m>>32, b)
		a1, c := bits.Add64(a1, m<<32, 0)
		a2, c = bits.Add64(a2, m>>32, c)
		a3, c = bits.Add64(a3, lo, c)
		return a1, a2, a3, hi + c
	}
	p1, p2, p3, p0 = step(p0, p1, p2, p3)
	p2, p3, p0, p1 = step(p1, p2, p3, p0)
	p3, p0, p1, p2 = step(p2, p3, p0, p1)
	p0, p1, p2, p3 = step(p3, p0, p1, p2)
	p0, c := bits.Add64(p0, p4, 0)
	p1, c = bits.Add64(p1, p5, c)
	p2, c = bits.Add64(p2, p6, c)
	p3, c = bits.Add64(p3, p7, c)
	q0, b := bits.Sub64(p0, 0xffffffffffffffff, 0)
	q1, b := bits.Sub64(p1, 0x00000000ffffffff, b)
	q2, b := bits.Sub64(p2, 0, b)
	q3, b := bits.Sub64(p3, 0xffffffff00000001, b)
	_, b = bits.Sub64(c, 0, b)
	z = z[:4]
	z[0] = q0 ^ (p0^q0)&-b
	z[1] = q1 ^ (p1^q1)&-b
	z[2] = q2 ^ (p2^q2)&-b
	z[3] = q3 ^ (p3^q3)&-b
}
