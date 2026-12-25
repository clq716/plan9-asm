package s2

import (
	"fmt"
	"testing"

	upstream "plan9asm/amd64_arm64_opt/emitCopyNoRepeat/upstream"
	"plan9asm/amd64_arm64_opt/internal/check"
)

type optFn = func(dst []byte, offset int, length int) int

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialEmitCopyNoRepeat)},
	{Name: "opt", Fn: emitCopyNoRepeat},
}

// ref follows emitCopyNoRepeat in encode_go.go of the same package.
func ref(offset, length int) (dst []byte) {
	if offset >= 65536 {
		for length > 64 {
			dst = append(dst, 63<<2|3, uint8(offset), uint8(offset>>8), uint8(offset>>16), uint8(offset>>24))
			length -= 64
		}
		if length == 0 {
			return dst
		}
		return append(dst, uint8(length-1)<<2|3, uint8(offset), uint8(offset>>8), uint8(offset>>16), uint8(offset>>24))
	}
	for length > 64 {
		dst = append(dst, 59<<2|2, uint8(offset), uint8(offset>>8))
		length -= 60
	}
	if length >= 12 || offset >= 2048 {
		return append(dst, uint8(length-1)<<2|2, uint8(offset), uint8(offset>>8))
	}
	return append(dst, uint8(offset>>8)<<5|uint8(length-4)<<2|1, uint8(offset))
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		one := func(offset, length, k int) {
			want := ref(offset, length)
			dst := check.Place[byte](k, len(want)) // no spare byte
			c := rec.Case(im.Name, fmt.Sprint("codes of ", min(len(want), 40), " bytes"), offset, length)
			got := im.Fn(dst, offset, length)
			if d := check.Diff(dst, want); d != "" || got != len(want) {
				t.Fatalf("%s offset=%d length=%d: returned %d want %d, %s", im.Name, offset, length, got, len(want), d)
			}
			c.Out(dst, got)
		}
		k := 0
		for _, offset := range []int{1, 7, 255, 256, 2047, 2048, 2049, 65535, 65536, 1<<32 - 1, 1 + rng.IntN(2047), 2048 + rng.IntN(60000), 65536 + rng.IntN(1<<30)} {
			for length := 4; length <= 140; length++ {
				one(offset, length, k)
				k++
			}
			for i := 0; i < 40; i++ {
				one(offset, 141+rng.IntN(1000<<(i%4)), k)
				k++
			}
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	dst := make([]byte, 1<<16)
	for _, c := range [][2]int{{256, 65}, {100, 8}, {4096, 8}, {4096, 100}, {100000, 10}, {4096, 4000}} {
		check.Bench(b, impls, fmt.Sprint("offset=", c[0], " length=", c[1]), c[1], func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(dst, c[0], c[1])
			}
		})
	}
	// Lengths and offsets that nobody can foresee, the output is appended as in the compressor.
	for _, bits := range []int{16, 20} {
		for _, mean := range []int{6, 20} {
			rng := check.NewRand(5)
			var in [8192][2]uint32
			sum := 0
			for i := range in {
				n := 4
				for rng.IntN(mean) != 0 {
					n++
				}
				in[i] = [2]uint32{uint32(1 + rng.Uint64()>>(64-bits+rng.IntN(bits-5))), uint32(n)}
				sum += n
			}
			check.Bench(b, impls, fmt.Sprint("append offset<1<<", bits, " mean=", mean+3), sum/len(in), func(fn optFn, N int) {
				d := 0
				for i := 0; i < N; i++ {
					p := &in[i%len(in)]
					d += fn(dst[d&0x7fff:], int(p[0]), int(p[1]))
				}
			})
		}
	}
}
