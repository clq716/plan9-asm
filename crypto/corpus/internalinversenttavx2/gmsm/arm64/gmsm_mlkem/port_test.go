//go:build arm64 || plan9_record

package mlkem

import (
	"fmt"
	"math/bits"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(*nttElement)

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
func refForward(f *nttElement) {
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
func refInverse(f *nttElement, factor uint32) {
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

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	edges := []fieldElement{0, 1, 2, refQ/2 - 1, refQ / 2, refQ/2 + 1, refQ - 2, refQ - 1}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		place := 0
		run := func(group string, in *nttElement) {
			t.Helper()
			f := golden.New[nttElement](place)
			place++
			*f = *in
			want := *in
			refInverse(&want, 1<<16%refQ)
			c := rec.Case(im.Name, group, f)
			im.Fn(f)
			if d := golden.Diff(f[:], want[:]); d != "" {
				t.Fatalf("%s %s: %s", im.Name, group, d)
			}
			c.Out(f)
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
		for i := range f { // a single coefficient reaches half of the outputs
			f = nttElement{}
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
			refForward(&f)
			run("edge outputs", &f)
		}
		for k := range 8 { // invert the forward transform
			random(&f)
			g := golden.New[nttElement](k)
			*g = f
			refForward(g)
			im.Fn(g)
			for i := range g {
				if want := uint32(f[i]) << 16 % refQ; uint32(g[i]) != want {
					t.Fatalf("%s: coefficient %d is %d, want %d", im.Name, i, g[i], want)
				}
			}
		}
		// Sums that need every intermediate reduction. 8 * 3072 leaves the most negative
		// remainder, 8 * 204 the most positive one.
		for i := range f {
			f[i] = 3072
		}
		run("overflow", &f)
		for g := 0; g < n; g += 16 {
			for i := range f {
				f[i] = 204
				if i/16 == g/16 {
					f[i] = refQ - 1
				}
			}
			run("overflow", &f)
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

// refReductions lists the coefficients that need a reduction after each layer.
var refReductions = [7][]uint8{
	2: {16, 17, 48, 49, 80, 81, 112, 113, 144, 145, 176, 177, 208, 209, 240, 241},
	3: {0, 1, 32, 33, 34, 35, 64, 65, 96, 97, 98, 99, 128, 129, 160, 161, 162, 163, 192, 193, 224, 225, 226, 227},
	4: {2, 3, 66, 67, 68, 69, 70, 71, 130, 131, 194, 195, 196, 197, 198, 199},
	5: {4, 5, 6, 7, 132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143},
}

// refFastInverse is the fastest portable version we know: signed Montgomery products between
// -q and q, and sums that are reduced only where they could overflow, as in circl's Kyber.
func refFastInverse(f *nttElement) {
	reduce := func(p int32) fieldElement {
		return fieldElement(uint32(p-int32(int16(p*62209))*refQ) >> 16)
	}
	k := 127
	for layer := range refReductions {
		l := 2 << layer
		for start := 0; start < n; start += 2 * l {
			zeta := int32(portMontZetas[k&127])
			k--
			lo, hi := f[start:start+l], f[start+l:start+2*l]
			for j, b := range hi {
				if j >= len(lo) {
					break
				}
				a := lo[j]
				lo[j] = a + b
				hi[j] = reduce(zeta * int32(int16(b-a)))
			}
		}
		for _, j := range refReductions[layer] {
			f[j] -= fieldElement((int32(int16(f[j]))*20159)>>26) * refQ
		}
	}
	for i, x := range f {
		y := int16(reduce(int32(int16(x)) * 1441)) // 2^32/128, |y| <= q
		y += y>>15&refQ - refQ                     // -q <= y <= 0
		f[i] = fieldElement(y + y>>15&refQ)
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
		refInverse(&want, 1<<16%refQ)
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
	golden.Bench(b, impls, "n=256", 2*n, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(f)
		}
	})
	golden.Ref(b, "go", "n=256", 2*n, func(N int) {
		for i := 0; i < N; i++ {
			refFastInverse(f)
		}
	})
}
