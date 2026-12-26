//go:build arm64 || plan9_record

package curve25519

import (
	"fmt"
	"math/big"
	"math/rand/v2"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(inout *[5]uint64)

const refMask = 1<<51 - 1

var portPrime = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 255), big.NewInt(19))

func portBig(x [5]uint64) *big.Int {
	v := new(big.Int)
	for i := 4; i >= 0; i-- {
		v.Lsh(v, 51)
		v.Add(v, new(big.Int).SetUint64(x[i]))
	}
	return v
}

// portSplit returns v in 51-bit limbs; limb 4 takes all bits from 204 up.
func portSplit(v *big.Int) (x [5]uint64) {
	v = new(big.Int).Set(v)
	for i := 0; i < 4; i++ {
		x[i] = new(big.Int).And(v, big.NewInt(refMask)).Uint64()
		v.Rsh(v, 51)
	}
	x[4] = v.Uint64()
	return x
}

// refFreeze is the definition: the limbs of the value modulo p.
func refFreeze(x [5]uint64) [5]uint64 {
	return portSplit(portBig(x).Mod(portBig(x), portPrime))
}

// portPasses are the three carry passes of the amd64 original, from limb 0 to
// limb 4 and the last carry times 19 back to limb 0.
func portPasses(x [5]uint64) [5]uint64 {
	for n := 0; n < 3; n++ {
		for i := 0; i < 4; i++ {
			x[i+1] += x[i] >> 51
			x[i] &= refMask
		}
		x[0] += 19 * (x[4] >> 51)
		x[4] &= refMask
	}
	return x
}

// portAmd64Wrong reports the inputs on which the amd64 original is wrong: after
// its carry passes the value is in [2^255-2^51, 2^255) but is not p, and its
// compare of limb 0 with 2^51-19 runs the wrong way round (see port.json).
func portAmd64Wrong(x [5]uint64) bool {
	y := portPasses(x)
	return y[1]&y[2]&y[3]&y[4] == refMask && y[0] != refMask-18
}

// portValue returns a number near p, 2^255 - 2^51, 2^255, 2p or 2^256, or a
// random one.
func portValue(r *rand.Rand) *big.Int {
	one := big.NewInt(1)
	near := []*big.Int{
		portPrime,
		new(big.Int).Sub(new(big.Int).Lsh(one, 255), new(big.Int).Lsh(one, 51)),
		new(big.Int).Lsh(one, 255),
		new(big.Int).Lsh(portPrime, 1),
		new(big.Int).Lsh(one, 256),
		new(big.Int).Lsh(one, 204),
	}
	if r.IntN(4) == 0 {
		return new(big.Int).Rsh(portBig([5]uint64{r.Uint64(), r.Uint64(), r.Uint64(), r.Uint64(), r.Uint64()}), 2+uint(r.IntN(40)))
	}
	v := new(big.Int).Add(near[r.IntN(len(near))], big.NewInt(r.Int64N(81)-40))
	return v.Abs(v)
}

// portLimbs moves part of every limb but the first into the one below it, so
// that the limbs exceed 51 bits as they do after additions; top bits from 51 to
// 62 per limb.
func portLimbs(r *rand.Rand, v *big.Int, top int) [5]uint64 {
	x := portSplit(v)
	for i := 3; i >= 0; i-- {
		t := r.Uint64N(1<<uint(top-51) + 1)
		if r.IntN(3) == 0 {
			t = 0
		}
		t = min(t, x[i+1])
		x[i+1] -= t
		x[i] += t << 51
	}
	return x
}

// portRandom returns limbs of 51 to 63 bits, special limb values, or a value
// near one of the edges in several representations.
func portRandom(r *rand.Rand, i int) [5]uint64 {
	var x [5]uint64
	switch i % 4 {
	case 0:
		for k := range x {
			x[k] = r.Uint64() >> (1 + r.IntN(13))
		}
	case 1:
		special := []uint64{0, 1, 18, 19, refMask - 19, refMask - 18, refMask - 17, refMask, refMask + 1, 1<<52 - 1, 1<<63 - 1}
		for k := range x {
			x[k] = special[r.IntN(len(special))]
		}
	default:
		x = portLimbs(r, portValue(r), 51+r.IntN(12))
	}
	return x
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for i, n := 0, 0; n < 1200; i++ {
			v := portRandom(rng, i)
			if portAmd64Wrong(v) {
				continue
			}
			x := golden.New[[5]uint64](n)
			*x = v
			c := rec.Case(im.Name, fmt.Sprint("n", n/30), x)
			im.Fn(x)
			c.Out(x)
			if want := refFreeze(v); *x != want {
				t.Fatalf("%s: %x: got %x want %x", im.Name, v, *x, want)
			}
			n++
		}
	})
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	x := portRandom(rng, 0)
	golden.Bench(b, impls, "call", 40, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			x[4] += uint64(i) << 51
			fn(&x)
		}
	})
	golden.Ref(b, "go", "call", 40, func(N int) {
		for i := 0; i < N; i++ {
			x[4] += uint64(i) << 51
			portReduceGo(&x)
		}
	})
}
