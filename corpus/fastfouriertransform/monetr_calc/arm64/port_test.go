//go:build arm64 || plan9_record

package calc

import (
	"math"
	"math/cmplx"
	"math/rand/v2"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(dst, src []complex128)

const portInverse = false

const portN = 4096

// portW holds exp(-2*pi*i*m/4096), or its conjugate for the inverse.
var portW = func() (w [portN]complex128) {
	for m := range w {
		s, c := math.Sincos(2 * math.Pi * float64(m%1024) / portN) // the argument is accurate in the first quadrant
		for range m / 1024 {
			s, c = c, -s
		}
		if portInverse {
			s = -s
		}
		w[m] = complex(c, -s)
	}
	return w
}()

// portScale returns x multiplied by the factor that the inverse applies to its input.
func portScale(x complex128) complex128 {
	if portInverse {
		return complex(real(x)/portN, imag(x)/portN)
	}
	return x
}

// refFFT returns the transform of the values x[start], x[start+step], ... It
// splits them into even and odd positions down to single values, which is
// another structure than the radix-8 passes of the port.
func refFFT(x []complex128, start, step int) []complex128 {
	if step == len(x) {
		return []complex128{portScale(x[start])}
	}
	even, odd := refFFT(x, start, 2*step), refFFT(x, start+step, 2*step)
	n := len(even)
	y := make([]complex128, 2*n)
	for k := range even {
		t := portW[k*step] * odd[k]
		y[k], y[k+n] = even[k]+t, even[k]-t
	}
	return y
}

// portFill writes values with exponents from e-20 to e+20 and random signs.
func portFill(r *rand.Rand, x []complex128, e int) {
	f := func() float64 {
		return math.Float64frombits(r.Uint64()&^(0x7ff<<52) | uint64(1003+e+r.IntN(41))<<52)
	}
	for i := range x {
		x[i] = complex(f(), f())
	}
}

// portNorm returns the square root of the sum of the squares of all parts, scaled like the input.
func portNorm(x []complex128) (s float64) {
	for _, v := range x {
		s = math.Hypot(s, cmplx.Abs(portScale(v)))
	}
	return s
}

// portWorst returns the largest difference of a part.
func portWorst(got, want []complex128) (d float64) {
	for i, w := range want {
		a, b := math.Abs(real(got[i])-real(w)), math.Abs(imag(got[i])-imag(w))
		if !(a <= d && b <= d) {
			d = max(a, b) // NaN stays
		}
	}
	return d
}

type portCase struct {
	group     string
	src, want []complex128
	bound     float64
}

// portCases returns random inputs, very large and very small ones, and single
// pulses, whose transform is known from the definition.
func portCases(r *rand.Rand) (cs []portCase) {
	big := 1000 // the sum of 4096 values of at most 2^1021 overflows, but not after scaling
	if !portInverse {
		big -= 14
	}
	for i, e := range []int{0, 0, big, -1002} {
		x := golden.Place[complex128](i, portN)
		portFill(r, x, e)
		cs = append(cs, portCase{"random", x, refFFT(x, 0, 1), 40*0x1p-53*portNorm(x) + 0x1p-1062})
	}
	for i := 0; i < 6; i++ {
		x := golden.Place[complex128](i, portN)
		clear(x)
		p := r.IntN(8) + 8*r.IntN(8) + 64*r.IntN(8) + 512*r.IntN(8)
		x[p] = complex(golden.Between(r, 1, 2), golden.Between(r, -2, -1))
		want := make([]complex128, portN)
		for k := range want {
			want[k] = portScale(x[p]) * portW[p*k%portN]
		}
		cs = append(cs, portCase{"pulse", x, want, 20 * 0x1p-53 * portNorm(x)})
	}
	// Both parts of the pulse are 0.67 of the largest float64: every output is
	// finite, but the sum of the parts is not.
	for i := 0; i < 8; i++ {
		x := golden.Place[complex128](i, portN)
		clear(x)
		p := i*512 + r.IntN(512)
		x[p] = complex(1.2e308*float64(1-i&1*2), 1.2e308*float64(1-i&2))
		want := make([]complex128, portN)
		for k := range want {
			want[k] = portScale(x[p]) * portW[p*k%portN]
		}
		cs = append(cs, portCase{"huge pulse", x, want, 20 * 0x1p-53 * portNorm(x)})
	}
	return cs
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	cases := portCases(golden.NewRand(1))
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for i, x := range cases {
			dst := golden.Place[complex128](i, portN)
			c := rec.Case(im.Name, x.group, x.src)
			im.Fn(dst, x.src)
			c.Near(portWorst(dst, x.want), 0, x.bound)
		}
	})
}

// TestPortNonFinite replaces one part of one input by NaN or an infinity.
// Every output depends on every input, so none may be finite.
func TestPortNonFinite(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		r := golden.NewRand(2)
		src, dst := golden.Buf[complex128](portN), golden.Buf[complex128](portN)
		portFill(r, src, 0)
		for i := 0; i < 12; i++ {
			p := r.IntN(portN)
			old, bad := src[p], []float64{math.NaN(), math.Inf(1), math.Inf(-1)}[i%3]
			if src[p] = complex(bad, imag(old)); i&1 == 1 {
				src[p] = complex(real(old), bad)
			}
			im.Fn(dst, src)
			for k, v := range dst {
				if !cmplx.IsNaN(v) && !cmplx.IsInf(v) {
					t.Fatalf("%s: input %d is %v, output %d is %v", im.Name, p, src[p], k, v)
				}
			}
			src[p] = old
		}
	})
}

// TestPortSpectrum chooses the results: all have a magnitude just below the
// largest float64, and none may overflow on the way.
func TestPortSpectrum(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		r := golden.NewRand(4)
		want, src, dst := golden.Buf[complex128](portN), golden.Buf[complex128](portN), golden.Buf[complex128](portN)
		for i := 0; i < 4; i++ {
			dist := 1 << r.IntN(12)
			for k := range want {
				switch i {
				case 0, 1: // any direction
					want[k] = portW[r.IntN(portN)]
				case 2: // eight directions
					want[k] = portW[512*r.IntN(8)]
				case 3: // two opposite directions
					want[k] = portW[512]
					if k&dist != 0 {
						want[k] = -want[k]
					}
				}
			}
			// src is the inverse transform, conj(F(conj(want)))/n, computed with small values.
			for k, v := range want {
				dst[k] = cmplx.Conj(v)
			}
			im.Fn(src, dst)
			for k, v := range src {
				src[k] = complex(real(v)/portN*0x1p1000, -imag(v)/portN*0x1p1000)
			}
			const scale = math.MaxFloat64 / 0x1p1000 * (1 - 0x1p-40)
			for k, v := range src {
				src[k] = complex(real(v)*scale, imag(v)*scale)
			}
			im.Fn(dst, src)
			for k, v := range dst {
				d := complex(real(v)/scale/0x1p1000, imag(v)/scale/0x1p1000) - want[k]
				if !(cmplx.Abs(d) <= 0x1p-46) {
					t.Fatalf("%s case %d: output %d is %v, want %v of the limit", im.Name, i, k, v, want[k])
				}
			}
		}
	})
}

// portGo is an iterative radix-4 transform with precomputed factors.
func portGo(dst, src []complex128) {
	dst, src = dst[:portN], src[:portN]
	for i := range portDigits {
		s := portDigits[i]
		dst[i] = portScale(src[s])
	}
	for h := 1; h < portN; h *= 4 {
		step := portN / (4 * h)
		for i := 0; i < portN; i += 4 * h {
			a, b, c, d := dst[i:i+h], dst[i+h:i+2*h], dst[i+2*h:i+3*h], dst[i+3*h:i+4*h]
			b, c, d = b[:len(a)], c[:len(a)], d[:len(a)]
			for k := range a {
				p, q, u := a[k], c[k], b[k]
				v := d[k]
				if k > 0 {
					u *= portW[k*step]
					q *= portW[2*k*step]
					v *= portW[3*k*step]
				}
				s0, s1, s2, s3 := p+q, p-q, u+v, u-v
				if s3 = complex(imag(s3), -real(s3)); portInverse {
					s3 = -s3
				}
				a[k], b[k], c[k], d[k] = s0+s2, s1+s3, s0-s2, s1-s3
			}
		}
	}
}

// portDigits reverses the six base-4 digits of its index.
var portDigits = func() (d [portN]uint16) {
	for i := range d {
		for j, x := 0, i; j < 6; j, x = j+1, x/4 {
			d[i] = d[i]*4 + uint16(x%4)
		}
	}
	return d
}()

func TestPortGo(t *testing.T) {
	for _, x := range portCases(golden.NewRand(3)) {
		dst := make([]complex128, portN)
		portGo(dst, x.src)
		if d := portWorst(dst, x.want); !(d <= x.bound) {
			t.Fatalf("%s: difference %g exceeds bound %g", x.group, d, x.bound)
		}
	}
}

func BenchmarkPort(b *testing.B) {
	src, dst := make([]complex128, portN), make([]complex128, portN)
	portFill(golden.NewRand(1), src, 0)
	golden.Bench(b, impls, "n=4096", 16*portN, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(dst, src)
		}
	})
	golden.Ref(b, "go", "n=4096", 16*portN, func(N int) {
		for i := 0; i < N; i++ {
			portGo(dst, src)
		}
	})
}
