//go:build arm64 || plan9_record

package fp25519

import (
	"encoding/binary"
	"math/big"
	"math/bits"
	"math/rand/v2"
	"testing"
)

// The reference: field operations written from their definition with loops over
// limbs. Every operation reports two events that random operands practically never
// produce: refRare, its last carry or borrow was folded back; refWrap, folding a
// product carried into the top once more and left a small number.

type refLimbs [4]uint64

var refRare, refWrap []bool

func refReset() { refRare, refWrap = refRare[:0], refWrap[:0] }

func refLoad(e *Elt) (v refLimbs) {
	for i := range v {
		v[i] = binary.LittleEndian.Uint64(e[8*i:])
	}
	return v
}

func refStore(e *Elt, v refLimbs) {
	for i := range v {
		binary.LittleEndian.PutUint64(e[8*i:], v[i])
	}
}

// refFold returns v + 38*top (mod 2^256-38) with at most one more fold.
func refFold(v refLimbs, top uint64) refLimbs {
	var c uint64
	for i, add := 0, top*38; i < 4; i, add = i+1, 0 {
		v[i], c = bits.Add64(v[i], add, c)
	}
	v[0] += c * 38
	refRare = append(refRare, c != 0)
	refWrap = append(refWrap, c == 0 && top != 0 && v[3] == 0)
	return v
}

func refAdd(x, y refLimbs) refLimbs {
	var c uint64
	for i := range x {
		x[i], c = bits.Add64(x[i], y[i], c)
	}
	return refFold(x, c)
}

// refBorrows is the number of limbs the fold of the last refSub borrowed from.
var refBorrows int

func refSub(x, y refLimbs) refLimbs {
	var b uint64
	for i := range x {
		x[i], b = bits.Sub64(x[i], y[i], b)
	}
	fold := refLimbs{b * 38}
	b, refBorrows = 0, 0
	for i := range x {
		x[i], b = bits.Sub64(x[i], fold[i], b)
		refBorrows += int(b)
	}
	x[0] -= b * 38
	refRare = append(refRare, b != 0)
	refWrap = append(refWrap, false)
	return x
}

// refScale returns the five limbs of x*k + a.
func refScale(x refLimbs, k uint64, a refLimbs) (lo refLimbs, top uint64) {
	for i := range x {
		h, l := bits.Mul64(x[i], k)
		var c uint64
		l, c = bits.Add64(l, a[i], 0)
		h += c
		l, c = bits.Add64(l, top, 0)
		lo[i], top = l, h+c
	}
	return lo, top
}

func refMul(x, y refLimbs) refLimbs {
	var lo, hi refLimbs // hi:lo is the running sum, shifted down one limb per row
	for i := range y {
		row, top := refScale(x, y[i], hi)
		lo[i] = row[0]
		hi = refLimbs{row[1], row[2], row[3], top}
	}
	return refFold(refScale(hi, 38, lo))
}

func refMulA24(x refLimbs) refLimbs { return refFold(refScale(x, 121666, refLimbs{})) }

// Helpers for choosing inputs.

var portPrime = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 255), big.NewInt(19))

func portBig(e *Elt) *big.Int {
	var b [32]byte
	for i := range b {
		b[31-i] = e[i]
	}
	return new(big.Int).SetBytes(b[:])
}

func portElt(v *big.Int) (e Elt) {
	b := v.FillBytes(make([]byte, 32))
	for i := range b {
		e[31-i] = b[i]
	}
	return e
}

// portLift returns v mod p or, just as often, that plus p.
func portLift(r *rand.Rand, v *big.Int) Elt {
	v = new(big.Int).Mod(v, portPrime)
	if r.IntN(2) == 1 {
		v.Add(v, portPrime)
	}
	return portElt(v)
}

func portMod(v *big.Int) *big.Int      { return v.Mod(v, portPrime) }
func portTimes(x, y *big.Int) *big.Int { return portMod(new(big.Int).Mul(x, y)) }
func portPlus(x, y *big.Int) *big.Int  { return portMod(new(big.Int).Add(x, y)) }
func portMinus(x, y *big.Int) *big.Int { return portMod(new(big.Int).Sub(x, y)) }
func portOver(x, y *big.Int) *big.Int {
	return portTimes(x, new(big.Int).ModInverse(y, portPrime))
}

func portRandBig(r *rand.Rand) *big.Int {
	e := portRandom(r, false)
	return portMod(portBig(&e))
}

// portSmall returns n or -n for a random n from lo to hi-1.
func portSmall(r *rand.Rand, lo, hi int64) *big.Int {
	v := big.NewInt(lo + r.Int64N(hi-lo))
	if r.IntN(2) == 1 {
		v.Neg(v)
	}
	return portMod(v)
}

// portTarget and portRoot return a small product, and a square root of one, as an
// operation modulo 2p must produce it: from 38 to 200 the last carry is folded
// back; from about 1500 on (wide) the fold before that one carries into the top.
func portTarget(r *rand.Rand, wide bool) *big.Int {
	if wide {
		return big.NewInt(1500 + r.Int64N(1<<40))
	}
	return big.NewInt(38 + r.Int64N(160))
}

func portRoot(r *rand.Rand, wide bool) *big.Int {
	if wide {
		return portSmall(r, 40, 1<<20)
	}
	return portSmall(r, 7, 14)
}

// portGap returns a difference that is just above a multiple of 2^64, 2^128 or
// 2^192 minus 38, so that folding a borrow runs through one to three limbs.
func portGap(r *rand.Rand) *big.Int {
	v := new(big.Int).Rsh(portRandBig(r), 2)
	n := uint(64 * (1 + r.IntN(3)))
	v.Lsh(v.Rsh(v, n), n)
	return v.Sub(v, big.NewInt(1+r.Int64N(38)))
}

// Limb values that make carries run through the whole number.
var portLimbs = []uint64{0, 1, 18, 19, 37, 38, 39, 1 << 63, 1<<63 - 1, ^uint64(0), ^uint64(0) - 18, ^uint64(0) - 37, ^uint64(0) - 38}

func portRandom(r *rand.Rand, edge bool) (e Elt) {
	for i := 0; i < 4; i++ {
		v := r.Uint64()
		if edge {
			v = portLimbs[r.IntN(len(portLimbs))]
		}
		binary.LittleEndian.PutUint64(e[8*i:], v)
	}
	return e
}

// portNear returns a value within 40 of 0 or of 2^256.
func portNear(r *rand.Rand) (e Elt) {
	v := refLimbs{r.Uint64N(41)}
	if r.IntN(2) == 1 {
		v = refLimbs{^r.Uint64N(41), ^uint64(0), ^uint64(0), ^uint64(0)}
	}
	refStore(&e, v)
	return e
}

func TestPortReference(t *testing.T) {
	if testing.Short() {
		t.Skip("checks the reference itself")
	}
	r := rand.New(rand.NewPCG(1, 2))
	for i := 0; i < 2000; i++ {
		a, b := portRandom(r, i%3 == 0), portRandom(r, i%2 == 0)
		if i%5 == 0 {
			a, b = portNear(r), portNear(r)
		}
		x, y := portBig(&a), portBig(&b)
		for op, c := range []struct {
			got  refLimbs
			want *big.Int
		}{
			{refAdd(refLoad(&a), refLoad(&b)), portPlus(x, y)},
			{refSub(refLoad(&a), refLoad(&b)), portMinus(x, y)},
			{refMul(refLoad(&a), refLoad(&b)), portTimes(x, y)},
			{refMulA24(refLoad(&a)), portTimes(x, big.NewInt(121666))},
		} {
			var e Elt
			refStore(&e, c.got)
			if portMod(portBig(&e)).Cmp(c.want) != 0 {
				t.Fatalf("operation %d: x=%x y=%x", op, a, b)
			}
		}
	}
}
