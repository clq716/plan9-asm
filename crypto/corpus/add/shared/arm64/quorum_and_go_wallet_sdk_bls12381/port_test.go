//go:build arm64 || plan9_record

package bls12381

import (
	"encoding/binary"
	"math/big"
	"math/bits"
	"math/rand/v2"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(c, a, b *fe)

// The BLS12-381 base field modulus p, least significant limb first.
const (
	portQ0 = 0xb9feffffffffaaab
	portQ1 = 0x1eabfffeb153ffff
	portQ2 = 0x6730d2a0f6b0f624
	portQ3 = 0x64774b84f38512bf
	portQ4 = 0x4b1ba7b6434bacd7
	portQ5 = 0x1a0111ea397fe69a
)

var (
	portP     = fe{portQ0, portQ1, portQ2, portQ3, portQ4, portQ5}
	portPrime = portBig(&portP)
	portR     = new(big.Int).Lsh(big.NewInt(1), 384)
)

func portBig(x *fe) *big.Int {
	var b [48]byte
	for i, w := range x {
		binary.BigEndian.PutUint64(b[40-8*i:], w)
	}
	return new(big.Int).SetBytes(b[:])
}

// portFe returns v mod 2^384.
func portFe(v *big.Int) (x fe) {
	var b [48]byte
	new(big.Int).Mod(v, portR).FillBytes(b[:])
	for i := range x {
		x[i] = binary.BigEndian.Uint64(b[40-8*i:])
	}
	return x
}

// refPort is the definition in arbitrary precision.
func refPort(a, b *fe) fe {
	s := new(big.Int).Add(portBig(a), portBig(b))
	s.Mod(s, portR)
	if s.Cmp(portPrime) >= 0 {
		s.Sub(s, portPrime)
	}
	return portFe(s)
}

// portGo is the plain Go version, without branches on the data.
//
//go:noinline
func portGo(c, a, b *fe) {
	var s0, s1, s2, s3, s4, s5 uint64
	var k uint64
	s0, k = bits.Add64(a[0], b[0], 0)
	s1, k = bits.Add64(a[1], b[1], k)
	s2, k = bits.Add64(a[2], b[2], k)
	s3, k = bits.Add64(a[3], b[3], k)
	s4, k = bits.Add64(a[4], b[4], k)
	s5, _ = bits.Add64(a[5], b[5], k)
	var t0, t1, t2, t3, t4, t5 uint64
	var l uint64
	t0, l = bits.Sub64(s0, portQ0, 0)
	t1, l = bits.Sub64(s1, portQ1, l)
	t2, l = bits.Sub64(s2, portQ2, l)
	t3, l = bits.Sub64(s3, portQ3, l)
	t4, l = bits.Sub64(s4, portQ4, l)
	t5, l = bits.Sub64(s5, portQ5, l)
	m := -l
	*c = fe{t0 ^ (s0^t0)&m, t1 ^ (s1^t1)&m, t2 ^ (s2^t2)&m, t3 ^ (s3^t3)&m, t4 ^ (s4^t4)&m, t5 ^ (s5^t5)&m}
}

func portReduced(r *rand.Rand) fe {
	var x fe
	for i := range x {
		x[i] = r.Uint64()
	}
	return portFe(new(big.Int).Mod(portBig(&x), portPrime))
}

// portEdge builds a number from limbs at which carries and borrows are
// generated, stopped or passed on.
func portEdge(r *rand.Rand) (x fe) {
	for i := range x {
		switch q := portP[i]; r.IntN(9) {
		case 0:
			x[i] = 0
		case 1:
			x[i] = 1
		case 2:
			x[i] = ^uint64(0)
		case 3:
			x[i] = q
		case 4:
			x[i] = q - 1
		case 5:
			x[i] = q + 1
		case 6:
			x[i] = ^q
		case 7:
			x[i] = 1 << 63
		default:
			x[i] = r.Uint64()
		}
	}
	return x
}

func portCases(r *rand.Rand, f func(group string, a, b fe)) {
	zero, one, top := fe{}, fe{1}, portFe(big.NewInt(-1))
	pm1, half := portFe(new(big.Int).Sub(portPrime, big.NewInt(1))), portFe(new(big.Int).Rsh(portPrime, 1))
	fixed := []fe{zero, one, pm1, portP, portFe(new(big.Int).Add(portPrime, big.NewInt(1))), half,
		portFe(new(big.Int).Add(portBig(&half), big.NewInt(1))), portFe(new(big.Int).Lsh(portPrime, 1)), top}
	for _, a := range fixed {
		for _, b := range fixed {
			f("fixed", a, b)
		}
	}
	for i := 0; i < 300; i++ {
		f("reduced", portReduced(r), portReduced(r))
		f("edge", portEdge(r), portEdge(r))
	}
	// One limb decides: the sum, the difference or the double differs from 0, p or
	// 2^384 by a power of two in one limb, so a borrow runs through all others.
	for i := 0; i < 400; i++ {
		a := portReduced(r)
		if i%4 == 3 {
			a = portEdge(r)
		}
		d := new(big.Int).Lsh(big.NewInt(r.Int64N(3)-1), uint(r.IntN(384)))
		if i%2 == 0 {
			d = new(big.Int).Lsh(big.NewInt(r.Int64N(3)-1), uint(64*r.IntN(6)))
		}
		v := portBig(&a)
		f("sum near p", a, portFe(d.Sub(new(big.Int).Add(portPrime, d), v)))
		f("equal", a, portFe(new(big.Int).Add(v, new(big.Int).Lsh(big.NewInt(r.Int64N(3)-1), uint(64*r.IntN(6))))))
		e := new(big.Int).Lsh(big.NewInt(r.Int64N(3)-1), uint(64*r.IntN(6)))
		f("sum near 2^384", a, portFe(e.Sub(e, v)))
		h := new(big.Int).Lsh(big.NewInt(r.Int64N(5)-2), uint(r.IntN(380)))
		if i%2 == 0 {
			h = new(big.Int).Lsh(big.NewInt(r.Int64N(5)-2), uint(64*r.IntN(6)))
		}
		f("near half p", portFe(new(big.Int).Add(h, portBig(&half))), a)
		f("near p", portFe(h.Add(h, portPrime)), a)
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		k := 0
		portCases(golden.NewRand(384), func(group string, va, vb fe) {
			k++
			a, c := golden.New[fe](k), golden.New[fe](k)
			*a = va
			b := golden.New[fe](k + 1)
			*b = vb
			want := refPort(a, b)
			var plain fe
			portGo(&plain, a, b)
			o := rec.Case(im.Name, group, a, b)
			im.Fn(c, a, b)
			if *c != want || plain != want {
				t.Fatalf("%s: a=%x b=%x: got %x want %x, plain Go %x", im.Name, va, vb, *c, want, plain)
			}
			o.Out(c)
			x, y, z := va, vb, va // the result may overwrite an operand
			im.Fn(&x, &x, b)
			im.Fn(&y, a, &y)
			im.Fn(&z, &z, &z)
			if same := refPort(a, a); x != want || y != want || z != same {
				t.Fatalf("%s: a=%x b=%x: aliased operands give another result", im.Name, va, vb)
			}
		})
	})
}

// "chained" waits for the previous result, "separate" works on
// 64 independent operands in turn.
func BenchmarkPort(b *testing.B) {
	r := golden.NewRand(3)
	var x fe
	var y, z [64]fe
	x = portReduced(r)
	for i := range y {
		y[i], z[i] = portReduced(r), portReduced(r)
	}
	golden.Bench(b, impls, "chained", 48, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x, &x, &y[0])
		}
	})
	golden.Ref(b, "go", "chained", 48, func(N int) {
		for i := 0; i < N; i++ {
			portGo(&x, &x, &y[0])
		}
	})
	golden.Bench(b, impls, "separate", 48, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			j := i % 64
			fn(&z[j], &y[j], &y[(j+1)%64])
		}
	})
	golden.Ref(b, "go", "separate", 48, func(N int) {
		for i := 0; i < N; i++ {
			j := i % 64
			portGo(&z[j], &y[j], &y[(j+1)%64])
		}
	})
}
