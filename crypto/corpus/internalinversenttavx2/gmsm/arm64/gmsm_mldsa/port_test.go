//go:build arm64 || plan9_record

package mldsa

import (
	"fmt"
	"math/bits"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(*nttElement)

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
func refNTT(f *nttElement) {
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

// refInverse is FIPS 204, Algorithm 42, times 2^32.
func refInverse(f *nttElement) {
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
		f[j] = fieldElement(uint64(f[j]) * 16382 % refQ) // 2^32/256
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	edges := []fieldElement{0, 1, 2, 8190, 8191, 8192, refQ / 2, refQ/2 + 1, 1 << 22, 1<<22 - 1, 1<<22 + 1, refQ - 8192, refQ - 8191, refQ - 2, refQ - 1}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		place := 0
		run := func(group string, in *nttElement) {
			t.Helper()
			s := golden.Place[fieldElement](place, n)
			place++
			copy(s, in[:])
			want := *in
			refInverse(&want)
			c := rec.Case(im.Name, group, s)
			im.Fn((*nttElement)(s))
			if d := golden.Diff(s, want[:]); d != "" {
				t.Fatalf("%s %s: %s", im.Name, group, d)
			}
			c.Out(s)
		}
		random := func(f *nttElement) {
			for i := range f {
				f[i] = fieldElement(rng.Uint32() % refQ)
			}
		}
		var f nttElement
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
			f = nttElement{}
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
			refNTT(&f)
			run("edge outputs", &f)
		}
		for k := 0; k < 8; k++ { // undoes the forward transform, up to the factor 2^32
			random(&f)
			s := golden.Place[fieldElement](k, n)
			copy(s, f[:])
			g := (*nttElement)(s)
			refNTT(g)
			im.Fn(g)
			for i := range g {
				if want := fieldElement(uint64(f[i]) << 32 % refQ); g[i] != want {
					t.Fatalf("%s round trip at %d: got %d want %d", im.Name, i, g[i], want)
				}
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

// portMont returns p / 2^32 mod q, below 2q for p < q*2^32.
func portMont(p uint64) fieldElement {
	return fieldElement((p + uint64(uint32(p)*4236238847)*refQ) >> 32)
}

// refFastInverse is the fastest portable version we know: Montgomery products below 2q, sums
// that are not reduced and stay below 256q as in circl's Dilithium, and one subtraction at the end.
func refFastInverse(f *nttElement) {
	k := 255
	for l := 1; l < n; l *= 2 {
		for start := 0; start < n; start += 2 * l {
			zeta := uint64(refQ - portMontZetas[k&255])
			k--
			lo, hi := f[start:start+l], f[start+l:start+2*l]
			for j, b := range hi {
				if j >= len(lo) {
					break
				}
				a := lo[j]
				lo[j] = a + b
				hi[j] = portMont(zeta * uint64(a+(256*refQ-b)))
			}
		}
	}
	for i, x := range f {
		x = portMont(41978*uint64(x)) - refQ
		f[i] = x + x>>31*refQ
	}
}

func TestPortFastReference(t *testing.T) {
	rng := golden.NewRand(2)
	for k := range 40 { // random coefficients, the largest ones, and only 0 and q-1
		var f nttElement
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
		refInverse(&want)
		if refFastInverse(&f); f != want {
			t.Fatal("the benchmark reference is wrong")
		}
	}
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	f := new(nttElement)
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
			refFastInverse(f)
		}
	})
}
