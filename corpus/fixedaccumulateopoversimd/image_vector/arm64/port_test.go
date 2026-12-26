//go:build arm64 || plan9_record

// Origin: refPlain from golang/image, vector/raster_fixed.go (BSD-3-Clause).

package vector

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(dst []uint8, src []uint32)

// refCover returns the coverage 0..0xffff after every item: the wrapping int32 sum,
// its absolute value (the minimum keeps its bits), shifted by two, clamped.
func refCover(src []uint32) []uint32 {
	out := make([]uint32, len(src))
	var acc uint32
	for i, v := range src {
		acc += v
		a := acc
		if int32(a) < 0 {
			a = -a
		}
		out[i] = min(a>>2, 0xffff)
	}
	return out
}

// portSrc returns increments. The sums move around zero, around the clamp and
// around the int32 minimum; k selects how.
func portSrc(rng *rand.Rand, k, n int) []uint32 {
	src := golden.Place[uint32](k, n)
	golden.FillEdge(rng, src)
	if k%4 == 0 {
		return src
	}
	var acc uint32
	for i := range src {
		u := rng.Uint32()
		target := u >> 13 // up to twice the clamp
		if u&1 != 0 {
			target = -target
		}
		switch u >> 1 & 15 {
		case 0:
			target = 1<<31 + u>>5%8 - 4
		case 1:
			target = 0x3fffc + u>>5%8 - 4
		case 2:
			target = -(0x3fffc + u>>5%8 - 4)
		case 3:
			target = 0
		case 4, 5, 6: // coverage 256*j
			target = (u >> 8 % 257) << 10
		}
		src[i] = target - acc
		acc = target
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
func refPlain(dst []uint8, src []uint32) {
	var acc int32
	for i, v := range src {
		acc += int32(v)
		a := acc
		if a < 0 {
			a = -a
		}
		m := min(uint32(a)>>2, 0xffff)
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
