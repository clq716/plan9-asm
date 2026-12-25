package s2

import (
	"fmt"
	"testing"

	upstream "plan9asm/amd64_arm64_opt/emitRepeat/upstream"
	"plan9asm/amd64_arm64_opt/internal/check"
)

type optFn = func(dst []byte, offset int, length int) int

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialEmitRepeat)},
	{Name: "opt", Fn: emitRepeat},
}

// ref follows emitRepeat in encode_go.go of the same package.
func ref(dst []byte, offset, length int) []byte {
	length -= 4
	if length <= 4 {
		return append(dst, uint8(length)<<2|1, 0)
	}
	if length < 8 && offset < 2048 {
		return append(dst, uint8(offset>>8)<<5|uint8(length)<<2|1, uint8(offset))
	}
	if length < 1<<8+4 {
		return append(dst, 5<<2|1, 0, uint8(length-4))
	}
	if length < 1<<16+1<<8 {
		length -= 1 << 8
		return append(dst, 6<<2|1, 0, uint8(length), uint8(length>>8))
	}
	const maxRepeat = 1<<24 - 1
	length -= 1 << 16
	left := 0
	if length >= maxRepeat {
		left = length - maxRepeat + 4
		length = maxRepeat - 4
	}
	dst = append(dst, 7<<2|1, 0, uint8(length), uint8(length>>8), uint8(length>>16))
	if left > 0 {
		return ref(dst, offset, left)
	}
	return dst
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		one := func(offset, length, k int) {
			want := ref(nil, offset, length)
			dst := check.Place[byte](k, len(want)) // no spare byte
			c := rec.Case(im.Name, fmt.Sprint("codes of ", len(want), " bytes"), offset, length)
			got := im.Fn(dst, offset, length)
			if d := check.Diff(dst, want); d != "" || got != len(want) {
				t.Fatalf("%s offset=%d length=%d: returned %d want %d, %s", im.Name, offset, length, got, len(want), d)
			}
			c.Out(dst, got)
		}
		k := 0
		for _, offset := range []int{1, 7, 255, 256, 2047, 2048, 2049, 65535, 65536, 1<<32 - 1, 1 + rng.IntN(2047), 1 + rng.IntN(1<<30)} {
			for length := 4; length <= 280; length++ {
				one(offset, length, k)
				k++
			}
		}
		const maxRepeat = 1<<24 - 1 + 65536
		for _, base := range []int{1 << 16, 1<<16 + 1<<8, maxRepeat, 2*maxRepeat - 8, 3 * maxRepeat, 1<<32 - 20} {
			for length := base - 20; length < base+20; length++ {
				one(1+rng.IntN(4000), length, k)
				k++
			}
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	dst := make([]byte, 1<<16)
	for _, c := range [][2]int{{4096, 8}, {100, 10}, {4096, 100}, {4096, 1000}} {
		check.Bench(b, impls, fmt.Sprint("offset=", c[0], " length=", c[1]), c[1], func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(dst, c[0], c[1])
			}
		})
	}
	// Lengths that nobody can foresee, the output is appended as in the compressor.
	for _, mean := range []int{6, 20} {
		rng := check.NewRand(5)
		var in [8192][2]uint32
		sum := 0
		for i := range in {
			n := 4
			for rng.IntN(mean) != 0 {
				n++
			}
			in[i] = [2]uint32{uint32(1 + rng.Uint64()>>(48+rng.IntN(15))), uint32(n)}
			sum += n
		}
		check.Bench(b, impls, fmt.Sprint("append mean=", mean+3), sum/len(in), func(fn optFn, N int) {
			d := 0
			for i := 0; i < N; i++ {
				p := &in[i%len(in)]
				d += fn(dst[d&0x7fff:], int(p[0]), int(p[1]))
			}
		})
	}
}
