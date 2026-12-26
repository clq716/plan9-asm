//go:build arm64 || plan9_record

// Origin: refPlain from golang/image, vector/raster_floating.go (BSD-3-Clause).

package vector

import (
	"fmt"
	"math"
	"math/rand/v2"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(dst []uint8, src []float32)

// refAdd rounds to nearest.
func refAdd(a, b float32) float32 { return a + b }

// refCover returns the coverage 0..0xffff after every item. Whole groups of four are
// summed as in the original, the last one to three items one after the other.
func refCover(src []float32) []uint32 {
	out := make([]uint32, len(src))
	var off float32
	i := 0
	put := func(x float32) {
		y := math.Float32frombits(math.Float32bits(x) &^ (1 << 31))
		if !(y < 1) {
			y = 1
		}
		out[i] = uint32(float32(y * 65535.99609375))
		i++
	}
	for i+4 <= len(src) {
		s0, s1, s2, s3 := src[i], src[i+1], src[i+2], src[i+3]
		s01 := refAdd(s0, s1)
		x3 := refAdd(refAdd(refAdd(s2, s3), s01), off)
		put(refAdd(s0, off))
		put(refAdd(s01, off))
		put(refAdd(refAdd(refAdd(s1, s2), s0), off))
		put(x3)
		off = x3
	}
	for i < len(src) {
		off = refAdd(src[i], off)
		put(off)
	}
	return out
}

// portSrc returns increments: large excursions that nearly cancel, so that rounding and
// the order of the additions change the coverage, sums on exact multiples of 2^-16,
// and at most one infinity or NaN per slice.
func portSrc(rng *rand.Rand, k, n int) []float32 {
	src := golden.Place[float32](k, n)
	if k == 7 {
		golden.FillF32(rng, src, true)
		return src
	}
	acc := 0.0
	for i := range src {
		u := rng.Uint32()
		var target float64
		switch u % 8 {
		case 0, 1: // rounded sums in and slightly above [-1, 1]
			target = golden.Between(rng, -1.2, 1.2)
		case 2: // exact
			target = float64(int32(u>>8%0x20001)-0x10000) / 0x10000
		case 3:
			target = float64(int32(u>>8%3) - 1)
		case 4:
			target = golden.Between(rng, -0x1p-15, 0x1p-15)
		case 5: // coverage 256*j
			target = (float64(u>>8%257) + 1.0/512) / 256
		default: // far away
			target = golden.Between(rng, -1, 1) * float64(uint32(1)<<(u>>8%20))
			if k == 1 || k == 2 {
				target = golden.Between(rng, -1, 1)
			}
		}
		src[i] = float32(target - acc)
		acc += float64(src[i])
	}
	if k == 5 || k == 6 {
		special := [...]uint32{0x7f800000, 0xff800000, 0x7fc00000, 0xffc00000, 0x7f7fffff, 0xff7fffff, 1, 1 << 31}
		for j := 0; j < min(n, k-4); j++ {
			src[rng.IntN(n)] = math.Float32frombits(special[rng.IntN(len(special))])
		}
	}
	return src
}

// refEdge returns the old byte for which the exact blended value (before rounding down)
// is as close as possible above an integer (up) or below one.
func refEdge(m uint32, up bool) byte {
	best, bestD := uint32(65280), 0
	for d := uint32(0); d < 256; d++ {
		r := (d*0xffff + (255-d)*m) % 65280
		if !up {
			r = 65279 - r
		}
		if r < best {
			best, bestD = r, int(d)
		}
	}
	return byte(bestD)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(40, 63, 64, 100, 257) {
			for k := 0; k < 8; k++ {
				src := portSrc(rng, k, n)
				dst := golden.Place[uint8](k+k/2, max(0, n+[]int{0, 1, 5, -1}[k%4]))
				golden.Fill(rng, dst)
				if k&1 == 0 && len(dst) >= n {
					for i, m := range refCover(src) {
						dst[i] = refEdge(m, i&1 == 0)
					}
				}
				want := append([]uint8(nil), dst...)
				if len(dst) >= n { // a short dst is left alone
					for i, m := range refCover(src) {
						want[i] = uint8(((uint32(want[i])*0x101*(0xffff-m))/0xffff + m) >> 8)
					}
				}
				c := rec.Case(im.Name, fmt.Sprint("n", n), dst, src)
				im.Fn(dst, src)
				if d := golden.Diff(dst, want); d != "" {
					t.Fatalf("%s n=%d k=%d: %s", im.Name, n, k, d)
				}
				c.Out(dst)
			}
		}
	})
}

// refPlain is the plain Go loop of the upstream package.
func refPlain(dst []uint8, src []float32) {
	var acc float32
	for i, v := range src {
		acc += v
		a := acc
		if a < 0 {
			a = -a
		}
		if a > 1 {
			a = 1
		}
		m := uint32(65535.99609375 * a)
		dst[i] = uint8(((uint32(dst[i])*0x101*(0xffff-m))/0xffff + m) >> 8)
	}
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(2)
	for _, n := range []int{3, 16, 60, 1024, 16384} {
		label, src, dst := fmt.Sprint("n=", n), portSrc(rng, 1, n), make([]uint8, n)
		golden.Bench(b, impls, label, 4*n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(dst, src)
			}
		})
		golden.Ref(b, "go", label, 4*n, func(N int) {
			for i := 0; i < N; i++ {
				refPlain(dst, src)
			}
		})
	}
}
