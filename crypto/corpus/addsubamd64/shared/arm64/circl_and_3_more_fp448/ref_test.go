//go:build arm64 || plan9_record

package fp448

import (
	"encoding/binary"
	"math/big"
	"math/bits"
	"math/rand/v2"
	"testing"
)

// The reference: field operations written from their definition with loops over
// limbs, p = 2^448-2^224-1. Every fold of a carry k out of the top limb, which is
// worth k + k<<224, reports which limbs carried; see the event constants.

type refLimbs [7]uint64

// Events that random operands practically never produce.
const (
	refRippled = 1 << iota // the first fold carried from limb 0 through limb 5
	refHalf                // it carried from limb 3 through limb 5, but not from limb 0
	refWrapped             // it carried out of the top again, and that second fold rippled into limb 3
	refAll     = 1<<iota - 1
)

var refEvents []int // one entry per operation

func refReset() { refEvents = refEvents[:0] }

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

// refFold returns v + k*2^448, or v - k*2^448 with op = bits.Sub64.
func refFold(v refLimbs, k uint64, op func(a, b, c uint64) (uint64, uint64)) refLimbs {
	event := 0
	for again := range 2 {
		var c uint64
		out := 0
		for i, d := range (refLimbs{0: k, 3: k << 32, 4: k >> 32}) {
			v[i], c = op(v[i], d, c)
			out |= int(c) << i
		}
		k = c
		switch {
		case again == 0 && out&63 == 63:
			event |= refRippled
		case again == 0 && out&63 == 56:
			event |= refHalf
		case again == 1 && out&7 == 7:
			event |= refWrapped
		}
	}
	refEvents = append(refEvents, event)
	return v
}

func refPlus(x, y refLimbs) (refLimbs, uint64) {
	var c uint64
	for i := range x {
		x[i], c = bits.Add64(x[i], y[i], c)
	}
	return x, c
}

func refAdd(x, y refLimbs) refLimbs {
	x, c := refPlus(x, y)
	return refFold(x, c, bits.Add64)
}

func refSub(x, y refLimbs) refLimbs {
	var b uint64
	for i := range x {
		x[i], b = bits.Sub64(x[i], y[i], b)
	}
	return refFold(x, b, bits.Sub64)
}

func refMul(x, y refLimbs) refLimbs {
	var p [14]uint64
	for i := range x {
		var top uint64
		for j := range y {
			h, l := bits.Mul64(x[i], y[j])
			var c uint64
			l, c = bits.Add64(l, p[i+j], 0)
			h += c
			l, c = bits.Add64(l, top, 0)
			p[i+j], top = l, h+c
		}
		p[i+7] = top
	}
	// h*2^448 for h = u + v*2^224 is h + (v + u*2^224) + v*2^224.
	var l, h, swapped, v refLimbs
	copy(l[:], p[:7])
	copy(h[:], p[7:])
	for i := range h {
		swapped[i] = h[(i+3)%7]>>32 | h[(i+4)%7]<<32
	}
	v[3] = h[3] >> 32 << 32
	copy(v[4:], h[4:])
	l, a := refPlus(l, h)
	l, b := refPlus(l, swapped)
	l, c := refPlus(l, v)
	return refFold(l, a+b+c, bits.Add64)
}

func refMulA24(x refLimbs) refLimbs { return refScale(x, refLimbs{}) }

// refScale returns 39082*x + a, folded once at the end.
func refScale(x, a refLimbs) refLimbs {
	var top uint64
	for i := range x {
		h, l := bits.Mul64(x[i], 39082)
		var c uint64
		l, c = bits.Add64(l, a[i], 0)
		h += c
		l, c = bits.Add64(l, top, 0)
		x[i], top = l, h+c
	}
	return refFold(x, top, bits.Add64)
}

// Helpers for choosing inputs.

func portPow(n uint) *big.Int { return new(big.Int).Lsh(big.NewInt(1), n) }

var (
	portPhi   = portPow(224)
	portPrime = new(big.Int).Sub(new(big.Int).Sub(portPow(448), portPhi), big.NewInt(1))
	portHalf  = new(big.Int).Rsh(new(big.Int).Add(portPrime, big.NewInt(1)), 1) // 1/2
)

func portBig(e *Elt) *big.Int {
	var b [56]byte
	for i := range b {
		b[55-i] = e[i]
	}
	return new(big.Int).SetBytes(b[:])
}

func portElt(v *big.Int) (e Elt) {
	var b [56]byte
	v.FillBytes(b[:])
	for i := range b {
		e[55-i] = b[i]
	}
	return e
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

// portTarget returns a value v such that an operation whose exact result is
// congruent to v very likely has the given event.
func portTarget(r *rand.Rand, event int, sub bool) *big.Int {
	top := new(big.Int).Lsh(new(big.Int).Rsh(portRandBig(r), 386), 384)
	low := portRandBig(r)
	low.Rsh(low, 225)
	switch event {
	case refRippled:
		low.SetInt64(r.Int64N(2))
		if sub {
			low.SetInt64(1)
		}
	case refWrapped: // the second fold starts at k*2^192-1, so it ends with a multiple of 2^192
		top.SetUint64(r.Uint64N(1<<32) + 1)
		top.Lsh(top, 192)
		if sub {
			top.Neg(top)
		}
		low.Set(portPhi)
	}
	if sub {
		low.Neg(low)
	}
	return top.Add(top, low)
}

// portSum returns operands whose sum has the given event.
func portSum(r *rand.Rand, event int) (x, y Elt) {
	if event != refWrapped {
		x = portRandom(r, false)
		return x, portElt(portMinus(portTarget(r, event, false), portBig(&x)))
	}
	// Both close to 2^448, sum = 2^449 - 2^224 - 2 + j*2^192.
	s := new(big.Int).Lsh(big.NewInt(1+r.Int64N(1<<31)), 192)
	v := new(big.Int).Rsh(portRandBig(r), 448-192)
	v.Sub(portPow(448), v.Add(v, big.NewInt(1)))
	s.Add(s, portPow(449)).Sub(s, portPhi).Sub(s, big.NewInt(2))
	return portElt(v), portElt(s.Sub(s, v))
}

// portDif returns operands whose difference has the given event.
func portDif(r *rand.Rand, event int) (x, y Elt) {
	if event != refWrapped {
		x = portRandom(r, false)
		return x, portElt(portMinus(portBig(&x), portTarget(r, event, true)))
	}
	// y - x = p + j*2^192 with x < 2^224.
	d := new(big.Int).Lsh(big.NewInt(1+r.Int64N(1<<31)), 192)
	v := new(big.Int).Rsh(portRandBig(r), 448-223)
	return portElt(v), portElt(d.Add(d, portPrime).Add(d, v))
}

// portRoot returns a square root of a target, with either sign.
func portRoot(r *rand.Rand, event int) *big.Int {
	for {
		if v := portTarget(r, event, false); big.Jacobi(v, portPrime) == 1 {
			v.ModSqrt(v, portPrime)
			if r.IntN(2) == 1 {
				v.Sub(portPrime, v)
			}
			return v
		}
	}
}

// Limb values that make carries run through the whole number.
var portLimbs = []uint64{0, 1, 2, 1 << 32, 1<<32 - 1, 1 << 63, 1<<63 - 1, ^uint64(0), ^uint64(0) - 1, 0xffffffff00000000, 0xfffffffeffffffff}

func portRandom(r *rand.Rand, edge bool) (e Elt) {
	for i := 0; i < 7; i++ {
		v := r.Uint64()
		if edge {
			v = portLimbs[r.IntN(len(portLimbs))]
		}
		binary.LittleEndian.PutUint64(e[8*i:], v)
	}
	return e
}

// portNear returns a value next to 0, 2^224, p or 2^448.
func portNear(r *rand.Rand) (e Elt) {
	v := new(big.Int)
	switch r.IntN(5) {
	case 1:
		v.Set(portPhi)
	case 2:
		v.Set(portPrime)
	case 3:
		v.Sub(portPow(448), big.NewInt(4))
	case 4:
		v = portRandBig(r)
		v.Rsh(v, 224)
	}
	if v.Add(v, big.NewInt(r.Int64N(7)-3)); v.Sign() < 0 {
		v.SetInt64(0)
	}
	return portElt(v)
}

// portLift returns v mod p, or that plus p if it fits and the coin says so.
func portLift(r *rand.Rand, v *big.Int) Elt {
	v = portMod(new(big.Int).Set(v))
	if v.Cmp(portPhi) <= 0 && r.IntN(2) == 1 {
		v.Add(v, portPrime)
	}
	return portElt(v)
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
			{refMulA24(refLoad(&a)), portTimes(x, big.NewInt(39082))},
			{refScale(refLoad(&a), refLoad(&b)), portPlus(portTimes(x, big.NewInt(39082)), y)},
		} {
			var e Elt
			refStore(&e, c.got)
			if portMod(portBig(&e)).Cmp(c.want) != 0 {
				t.Fatalf("operation %d: x=%x y=%x", op, a, b)
			}
		}
	}
	refReset()
}
