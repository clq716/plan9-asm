//go:build arm64 || plan9_record

package mlkem

import (
	"fmt"
	"math/bits"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(*ringElement)

const refQ = 3329

func refPow(b, e uint32) uint32 {
	r := uint32(1)
	for ; e > 0; e >>= 1 {
		if e&1 != 0 {
			r = r * b % refQ
		}
		b = b * b % refQ
	}
	return r
}

// refZetas holds 17^BitRev7(k) mod q, FIPS 203 Appendix A.
var refZetas = func() (z [128]uint32) {
	for k := range z {
		z[k] = refPow(17, uint32(bits.Reverse8(uint8(k))>>1))
	}
	return z
}()

// refForward is FIPS 203, Algorithm 9.
func refForward(f *ringElement) {
	k := 0
	for l := 128; l >= 2; l /= 2 {
		for start := 0; start < n; start += 2 * l {
			k++
			for j := start; j < start+l; j++ {
				t := refZetas[k] * uint32(f[j+l]) % refQ
				a := uint32(f[j])
				f[j+l] = fieldElement((a + refQ - t) % refQ)
				f[j] = fieldElement((a + t) % refQ)
			}
		}
	}
}

// refInverse is FIPS 203, Algorithm 10, times factor.
func refInverse(f *ringElement, factor uint32) {
	k := 128
	for l := 2; l <= 128; l *= 2 {
		for start := 0; start < n; start += 2 * l {
			k--
			for j := start; j < start+l; j++ {
				a, b := uint32(f[j]), uint32(f[j+l])
				f[j] = fieldElement((a + b) % refQ)
				f[j+l] = fieldElement(refZetas[k] * (b + refQ - a) % refQ)
			}
		}
	}
	for j := range f {
		f[j] = fieldElement(uint32(f[j]) * 3303 % refQ * factor % refQ) // 3303 = 1/128
	}
}

// refEval evaluates f at the point that belongs to coefficient i, the definition:
// f mod X^2 - 17^(2 BitRev7(i/2) + 1).
func refEval(f *ringElement, i int) fieldElement {
	x := refPow(17, 2*uint32(bits.Reverse8(uint8(i/2))>>1)+1)
	s := uint32(0)
	for j := n - 2 + i%2; j >= 0; j -= 2 {
		s = (s*x + uint32(f[j])) % refQ
	}
	return fieldElement(s)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	edges := []fieldElement{0, 1, 2, refQ/2 - 1, refQ / 2, refQ/2 + 1, refQ - 2, refQ - 1}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		place := 0
		run := func(group string, in *ringElement) {
			t.Helper()
			f := golden.New[ringElement](place)
			place++
			*f = *in
			want := *in
			refForward(&want)
			c := rec.Case(im.Name, group, f)
			im.Fn(f)
			if d := golden.Diff(f[:], want[:]); d != "" {
				t.Fatalf("%s %s: %s", im.Name, group, d)
			}
			c.Out(f)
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
		for i := range f { // a single coefficient reaches half of the outputs
			f = ringElement{}
			f[i] = refQ - 1
			run(fmt.Sprint("single", i/32), &f)
		}
		for range 64 {
			random(&f)
			run("random", &f)
		}
		for range 64 { // only 0 and q-1
			for i := range f {
				f[i] = fieldElement(rng.Uint32()&1) * (refQ - 1)
			}
			run("extremes", &f)
		}
		for range 64 { // outputs next to the limits of the last reduction
			for i := range f {
				f[i] = edges[rng.Uint32()%uint32(len(edges))]
			}
			refInverse(&f, 1)
			run("edge outputs", &f)
		}
		for k := range 8 { // compare with the definition, and invert
			random(&f)
			g := golden.New[ringElement](k)
			*g = f
			im.Fn(g)
			for i := k; i < n; i += 8 {
				if want := refEval(&f, i); g[i] != want {
					t.Fatalf("%s evaluation at %d: got %d want %d", im.Name, i, g[i], want)
				}
			}
			if refInverse(g, 1); *g != f {
				t.Fatalf("%s: inverse does not restore the input", im.Name)
			}
		}
	})
}

// portMontZetas are the factors of the plain Go version, times 2^16.
var portMontZetas = func() (z [128]uint16) {
	for k := range z {
		z[k] = uint16(refZetas[k] << 16 % refQ)
	}
	return z
}()

// refFastForward is the fastest portable version we know: signed Montgomery products between
// -q and q, sums that grow by q per layer to 8q as in circl's Kyber, and one reduction at the end.
func refFastForward(f *ringElement) {
	k := 1
	for l := 128; l >= 2; l /= 2 {
		for start := 0; start < n; start += 2 * l {
			zeta := int32(portMontZetas[k&127])
			k++
			lo, hi := f[start:start+l], f[start+l:start+2*l]
			for j, b := range hi {
				if j >= len(lo) {
					break
				}
				p := zeta * int32(int16(b))
				t := fieldElement(uint32(p-int32(int16(p*62209))*refQ) >> 16)
				a := lo[j]
				hi[j] = a - t
				lo[j] = a + t
			}
		}
	}
	for i, x := range f {
		y := int16(x)
		y -= int16((int32(y)*20159)>>26)*refQ + refQ // -q <= y <= 0
		f[i] = fieldElement(y + y>>15&refQ)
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
		refForward(&want)
		if refFastForward(&f); f != want {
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
	golden.Bench(b, impls, "n=256", 2*n, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(f)
		}
	})
	golden.Ref(b, "go", "n=256", 2*n, func(N int) {
		for i := 0; i < N; i++ {
			refFastForward(f)
		}
	})
}
