package xxh32

import (
	"encoding/binary"
	"fmt"
	"math/bits"
	"testing"

	"plan9asm/amd64_arm64_opt/internal/check"
	upstream "plan9asm/amd64_arm64_opt/update/upstream"
)

type optFn = func(v *[4]uint32, buf *[16]byte, input []byte)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialUpdate)},
	{Name: "opt", Fn: update},
}

// refUpdate is the XXH32 round over buf and then every full 16-byte block of input.
func refUpdate(v *[4]uint32, buf *[16]byte, input []byte) {
	const p1, p2 = 2654435761, 2246822519
	round := func(b []byte) {
		for i := range v {
			v[i] = bits.RotateLeft32(v[i]+binary.LittleEndian.Uint32(b[4*i:])*p2, 13) * p1
		}
	}
	if buf != nil {
		round(buf[:])
	}
	for ; len(input) >= 16; input = input[16:] {
		round(input)
	}
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for _, n := range check.Lens(200, 255, 256, 257, 1000, 4096) {
			for k := 0; k < 6; k++ {
				in := check.Place[byte](k, n)
				if k >= 4 {
					in = check.Off[byte](2*k-5, n) // not aligned
				}
				check.Fill(rng, in)
				v := check.New[[4]uint32](k)
				*v = [4]uint32{rng.Uint32(), rng.Uint32(), rng.Uint32(), rng.Uint32()}
				var buf *[16]byte
				if k&1 == 1 || n%5 == 0 {
					buf = check.New[[16]byte](k + 1)
					check.Fill(rng, buf[:])
				}
				if k == 2 {
					for i := range in {
						in[i] = 0xff
					}
					*v = [4]uint32{0, ^uint32(0), 1, 1 << 31}
				}
				want := *v
				refUpdate(&want, buf, in)
				c := rec.Case(im.Name, fmt.Sprint("n", n, "buf", buf != nil), v, buf, in)
				im.Fn(v, buf, in)
				if *v != want {
					t.Fatalf("%s n=%d k=%d buf=%v: %x, want %x", im.Name, n, k, buf != nil, *v, want)
				}
				c.Out(v)
			}
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	for _, n := range []int{16, 64, 1024, 65536} {
		input := make([]byte, n)
		check.Fill(check.NewRand(3), input)
		v := [4]uint32{1, 2, 3, 4}
		check.Bench(b, impls, fmt.Sprint("n=", n), n, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(&v, nil, input)
			}
		})
	}
	// a write that completes the 16 buffered bytes first
	input := make([]byte, 1008)
	var buf [16]byte
	v := [4]uint32{1, 2, 3, 4}
	check.Bench(b, impls, "buf+1008", 1024, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn(&v, &buf, input)
		}
	})
}
