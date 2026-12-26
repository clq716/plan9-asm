//go:build arm64 || plan9_record

package mldsa

import (
	"fmt"
	"math/bits"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(*ringElement)

const refQ = 8380417

func refPow(b, e uint64) uint64 {
	r := uint64(1)
	for ; e > 0; e >>= 1 {
		if e&1 != 0 {
			r = r * b % refQ
		}
		b = b * b % refQ
	}
	return r
}

// refZetas holds 1753^BitRev8(k) mod q, FIPS 204 Appendix B.
var refZetas = func() (z [n]uint64) {
	for k := range z {
		z[k] = refPow(1753, uint64(bits.Reverse8(uint8(k))))
	}
	return z
}()

// refNTT is FIPS 204, Algorithm 41.
func refNTT(f *ringElement) {
	k := 0
	for l := 128; l >= 1; l /= 2 {
		for start := 0; start < n; start += 2 * l {
			k++
			for j := start; j < start+l; j++ {
				t := refZetas[k] * uint64(f[j+l]) % refQ
				a := uint64(f[j])
				f[j+l] = fieldElement((a + refQ - t) % refQ)
				f[j] = fieldElement((a + t) % refQ)
			}
		}
	}
}

// refInverse is FIPS 204, Algorithm 42.
func refInverse(f *ringElement) {
	k := 256
	for l := 1; l < 256; l *= 2 {
		for start := 0; start < n; start += 2 * l {
			k--
			for j := start; j < start+l; j++ {
				a, b := uint64(f[j]), uint64(f[j+l])
				f[j] = fieldElement((a + b) % refQ)
				f[j+l] = fieldElement(refZetas[k] * (b + refQ - a) % refQ)
			}
		}
	}
	for j := range f {
		f[j] = fieldElement(uint64(f[j]) * 8347681 % refQ) // 1/256
	}
}

// refEval evaluates f at 1753^(2*BitRev8(i)+1), the definition of coefficient i.
func refEval(f *ringElement, i int) fieldElement {
	x := refPow(1753, 2*uint64(bits.Reverse8(uint8(i)))+1)
	s := uint64(0)
	for j := n - 1; j >= 0; j-- {
		s = (s*x + uint64(f[j])) % refQ
	}
	return fieldElement(s)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	edges := []fieldElement{0, 1, 2, 8190, 8191, 8192, refQ / 2, refQ/2 + 1, 1 << 22, 1<<22 - 1, 1<<22 + 1, refQ - 8192, refQ - 8191, refQ - 2, refQ - 1}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		place := 0
		run := func(group string, in *ringElement) {
			t.Helper()
			s := golden.Place[fieldElement](place, n)
			place++
			copy(s, in[:])
			want := *in
			refNTT(&want)
			c := rec.Case(im.Name, group, s)
			im.Fn((*ringElement)(s))
			if d := golden.Diff(s, want[:]); d != "" {
				t.Fatalf("%s %s: %s", im.Name, group, d)
			}
			c.Out(s)
		}
		random := func(f *ringElement) {
			for i := range f {
				f[i] = fieldElement(rng.Uint32() % refQ)
			}
		}
		var f ringElement
		for _, v := range edges { // constant, alternating and half-and-half inputs
			for period := 1; period <= 256; period *= 2 {
				for i := range f {
					f[i] = v
					if i/period%2 != 0 {
						f[i] = refQ - 1 - v
					}
				}
				run("pattern", &f)
			}
		}
		for i := range f { // a single coefficient reaches every output
			f = ringElement{}
			f[i] = refQ - 1
			run(fmt.Sprint("single", i/32), &f)
		}
		for k := 0; k < 64; k++ {
			random(&f)
			run("random", &f)
		}
		for k := 0; k < 64; k++ { // only 0 and q-1
			for i := range f {
				f[i] = fieldElement(rng.Uint32()&1) * (refQ - 1)
			}
			run("extremes", &f)
		}
		for k := 0; k < 64; k++ { // outputs next to the limits of every reduction step
			for i := range f {
				f[i] = edges[rng.Uint32()%uint32(len(edges))]
			}
			refInverse(&f)
			run("edge outputs", &f)
		}
		for k := 0; k < 8; k++ { // compare with the definition, and invert
			random(&f)
			s := golden.Place[fieldElement](k, n)
			copy(s, f[:])
			g := (*ringElement)(s)
			im.Fn(g)
			for i := k; i < n; i += 8 {
				if want := refEval(&f, i); g[i] != want {
					t.Fatalf("%s evaluation at %d: got %d want %d", im.Name, i, g[i], want)
				}
			}
			if refInverse(g); *g != f {
				t.Fatalf("%s: inverse does not restore the input", im.Name)
			}
		}
	})
}

// portMontZetas are the factors of the plain Go version, times 2^32.
var portMontZetas = func() (z [n]uint32) {
	for k := range z {
		z[k] = uint32((refZetas[k] << 32) % refQ)
	}
	return z
}()

// refFastNTT is the fastest portable version we know: Montgomery products below 2q, sums
// that grow by 2q per layer to 17q as in circl's Dilithium, and one reduction at the end.
func refFastNTT(f *ringElement) {
	k := 1
	for l := 128; l >= 1; l /= 2 {
		for start := 0; start < n; start += 2 * l {
			zeta := uint64(portMontZetas[k&255])
			k++
			lo, hi := f[start:start+l], f[start+l:start+2*l]
			for j, b := range hi {
				if j >= len(lo) {
					break
				}
				p := zeta * uint64(b)
				t := fieldElement((p + uint64(uint32(p)*4236238847)*refQ) >> 32)
				a := lo[j]
				hi[j] = a + 2*refQ - t
				lo[j] = a + t
			}
		}
	}
	for i, x := range f {
		x = x&0x7fffff + x>>23*8191 - refQ // -q <= x < q
		f[i] = x + x>>31*refQ
	}
}

func TestPortFastReference(t *testing.T) {
	rng := golden.NewRand(2)
	for k := range 40 { // random coefficients, the largest ones, and only 0 and q-1
		var f ringElement
		for i := range f {
			switch k % 4 {
			case 0:
				f[i] = refQ - 1
			case 1:
				f[i] = fieldElement(rng.Uint32()&1) * (refQ - 1)
			default:
				f[i] = fieldElement(rng.Uint32() % refQ)
			}
		}
		want := f
		refNTT(&want)
		if refFastNTT(&f); f != want {
			t.Fatal("the benchmark reference is wrong")
		}
	}
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	f := new(ringElement)
	for i := range f {
		f[i] = fieldElement(rng.Uint32() % refQ)
	}
	golden.Bench(b, impls, "n=256", 4*n, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(f)
		}
	})
	golden.Ref(b, "go", "n=256", 4*n, func(N int) {
		for i := 0; i < N; i++ {
			refFastNTT(f)
		}
	})
}
