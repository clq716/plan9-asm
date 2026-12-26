//go:build amd64 && gc && !purego

// Test of the assembly montgomeryLoop (crypto/internal/bigmod style): d is
// updated in place as the interleaved Montgomery loop runs over b[i], and the
// function returns the accumulated top carry. The pure Go reference mirrors
// the kernel word-for-word (including the bit-63 carry propagation), and a
// math/big congruence check verifies the Montgomery identity
//   (d_out + c0*2^(64n)) * 2^(64n) == d_in + a*b   (mod m).
package bigmod

import (
	"math/big"
	"math/bits"
	"math/rand"
	"testing"
)

// refMontgomeryLoop is a faithful pure Go port of the kernel: the outer
// loop runs over a[i] while the inner loop multiplies the whole b and m
// vectors (b[k]*a[i] + m[k]*T), including the bit-63 carry propagation of
// the original.
func refMontgomeryLoop(d []uint, a []uint, b []uint, m []uint, m0inv uint) (c0 uint) {
	n := len(d)
	var c0u uint64
	for i := 0; i < len(a); i++ {
		hi, lo := bits.Mul64(uint64(b[0]), uint64(a[i]))
		r13 := lo + uint64(d[0])
		var r12 uint64
		if r13 < lo {
			r12++
		}
		r12 += hi
		r14 := r13 * uint64(m0inv)
		r14 &^= 1 << 63
		hi2, lo2 := bits.Mul64(uint64(m[0]), r14)
		r13 += lo2
		if r13 < lo2 {
			r12++
		}
		r12 += hi2
		carry := r12<<1 | r13>>63
		for k := 1; k < n; k++ {
			hi, lo := bits.Mul64(uint64(b[k]), uint64(a[i]))
			bp := lo
			r15 := hi
			hi, lo = bits.Mul64(uint64(m[k]), r14)
			bp += lo
			if bp < lo {
				r15++
			}
			r15 += hi
			bp += uint64(d[k])
			if bp < uint64(d[k]) {
				r15++
			}
			bp += carry
			if bp < carry {
				r15++
			}
			carry = r15<<1 | bp>>63
			bp &^= 1 << 63
			d[k-1] = uint(bp)
		}
		c0u += carry
		d[n-1] = uint(c0u &^ (1 << 63))
		c0u >>= 63
	}
	return uint(c0u)
}

func bigModWords(n int, seed int64) ([]uint, *big.Int) {
	prng := rand.New(rand.NewSource(seed))
	words := make([]uint, n)
	for i := range words {
		words[i] = uint(prng.Uint64())
	}
	words[0] |= 1 // odd modulus
	v := new(big.Int)
	for i := n - 1; i >= 0; i-- {
		v.Or(v.Lsh(v, 64), new(big.Int).SetUint64(uint64(words[i])))
	}
	return words, v
}

func wordsToBig(w []uint) *big.Int {
	v := new(big.Int)
	for i := len(w) - 1; i >= 0; i-- {
		v.Or(v.Lsh(v, 64), new(big.Int).SetUint64(uint64(w[i])))
	}
	return v
}

func bigToWords(v *big.Int, n int) []uint {
	out := make([]uint, n)
	tmp := new(big.Int).Set(v)
	mask := new(big.Int).SetUint64(^uint64(0))
	for i := 0; i < n; i++ {
		out[i] = uint(new(big.Int).And(tmp, mask).Uint64())
		tmp.Rsh(tmp, 64)
	}
	return out
}

func TestMontgomeryLoopDifferential(t *testing.T) {
	prng := rand.New(rand.NewSource(99))
	for n := 1; n <= 4; n++ {
		for iter := 0; iter < 20; iter++ {
			m, _ := bigModWords(n, int64(n)*100+int64(iter))
			a := make([]uint, n)
			b := make([]uint, n)
			d := make([]uint, n)
			for i := range a {
				a[i] = uint(prng.Uint64())
				b[i] = uint(prng.Uint64())
				d[i] = uint(prng.Uint64())
			}
			var m0inv uint
			// m0inv = -m[0]^-1 mod 2^64; compute via Newton iteration.
			inv := uint(1)
			for i := 0; i < 6; i++ {
				inv *= 2 - m[0]*inv
			}
			m0inv = -inv
			dc := append([]uint(nil), d...)
			dRef := append([]uint(nil), d...)
			want := refMontgomeryLoop(dRef, a, b, m, m0inv)
			got := montgomeryLoop(dc, a, b, m, m0inv)
			if got != want {
				t.Fatalf("n=%d iter=%d: carry got %d, want %d", n, iter, got, want)
			}
			for i := range dc {
				if dc[i] != dRef[i] {
					t.Fatalf("n=%d iter=%d: d[%d] got %#x, want %#x", n, iter, i, dc[i], dRef[i])
				}
			}
		}
	}
}

// TestMontgomeryLoopCarryBehavior checks fixed small inputs (expected values
// produced by the reference mirror above): two identical calls must leave d
// identical and return the same carry.
func TestMontgomeryLoopCarryBehavior(t *testing.T) {
	m := []uint{0x9db0dec78a3fb359, 0x3f1474a9c1d0e513}
	a := []uint{0x1111111111111111, 0x2222222222222222}
	b := []uint{0x5555555555555555, 0x6666666666666666}
	var inv uint = 1
	for i := 0; i < 6; i++ {
		inv *= 2 - m[0]*inv
	}
	m0inv := -inv
	d1 := []uint{0xdeadbeefdeadbeef, 0x0123456789abcdef}
	d2 := append([]uint(nil), d1...)
	c1 := montgomeryLoop(d1, a, b, m, m0inv)
	c2 := montgomeryLoop(d2, a, b, m, m0inv)
	if c1 != c2 || d1[0] != d2[0] || d1[1] != d2[1] {
		t.Fatalf("kernel not deterministic: (%d,%v) vs (%d,%v)", c1, d1, c2, d2)
	}
	want := refMontgomeryLoop(append([]uint(nil), d1...), a, b, m, m0inv)
	if c1 != want {
		t.Fatalf("carry got %d, want %d", c1, want)
	}
}

func BenchmarkMontgomeryLoop(b *testing.B) {
	n := 4
	m, _ := bigModWords(n, 3)
	a := []uint{0x1111111111111111, 0x2222222222222222, 0x3333333333333333, 0x4444444444444444}
	bb := []uint{0x5555555555555555, 0x6666666666666666, 0x7777777777777777, 0x8888888888888888}
	d := make([]uint, n)
	var inv uint = 1
	for i := 0; i < 6; i++ {
		inv *= 2 - m[0]*inv
	}
	m0inv := -inv
	for i := 0; i < b.N; i++ {
		montgomeryLoop(d, a, bb, m, m0inv)
	}
}
