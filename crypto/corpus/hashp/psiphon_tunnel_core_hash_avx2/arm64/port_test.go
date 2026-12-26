//go:build arm64 || plan9_record

package hash_avx2

import (
	"fmt"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(left, right *[64]uint32, flags uint32, key *[8]uint32, out *[64]uint32, n int)

// refHashP computes the parents one after the other with the given compression.
func refHashP(left, right *[64]uint32, flags uint32, key *[8]uint32) (out [64]uint32) {
	for i := 0; i < 8; i++ {
		var block [16]uint32
		for j := 0; j < 8; j++ {
			block[j], block[8+j] = left[8*j+i], right[8*j+i]
		}
		h := refCompress(key, &block, 0, 64, flags&0xff)
		for j := 0; j < 8; j++ {
			out[8*j+i] = h[j]
		}
	}
	return out
}

func portCase(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, left, right *[64]uint32, flags uint32, key *[8]uint32, out *[64]uint32, n int) {
	t.Helper()
	want := refHashP(left, right, flags, key)
	c := rec.Case(im.Name, group, left, right, flags, key, n)
	im.Fn(left, right, flags, key, out, n)
	if d := golden.Diff(out[:], want[:]); d != "" {
		t.Fatalf("%s %s: %s", im.Name, group, d)
	}
	c.Out(out)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		// Every pointer is next to an inaccessible page, before or behind.
		args := func(k int) (left, right *[64]uint32, key *[8]uint32, out *[64]uint32) {
			left, right = golden.New[[64]uint32](k), golden.New[[64]uint32](k/2)
			key, out = golden.New[[8]uint32](k/4), golden.New[[64]uint32](k/8)
			golden.Fill(rng, left[:])
			golden.Fill(rng, right[:])
			golden.Fill(rng, key[:])
			return
		}
		for i := 0; i < 48; i++ {
			left, right, key, out := args(i)
			portCase(t, rec, im, fmt.Sprint("n", i%12-1), left, right, 4|uint32(i)&0xf8, key, out, i%12-1)
		}
		for i := 0; i < 32; i++ { // the high bits of flags are ignored
			left, right, key, out := args(i)
			portCase(t, rec, im, "flags", left, right, 1<<i|rng.Uint32()&^0xff, key, out, 8)
		}
		for i := 0; i < 32; i++ {
			left, right, key, out := args(i)
			golden.FillEdge(rng, left[:])
			golden.FillEdge(rng, right[:])
			golden.FillEdge(rng, key[:])
			portCase(t, rec, im, "extremes", left, right, 4, key, out, 8)
		}
		// One word in one lane, all others zero.
		for i := 0; i < 128; i += 3 {
			left, right, key, out := args(i)
			clear(left[:])
			clear(right[:])
			(*[2]*[64]uint32{left, right}[i/64])[i%64] = 1 << (i % 32)
			portCase(t, rec, im, "oneword", left, right, 4, key, out, 8)
		}
		// out over an input, or shifted against it.
		for i := 0; i < 16; i++ {
			left, right, key, _ := args(i)
			portCase(t, rec, im, "out=left", left, right, 4, key, left, 8)
			left, right, key, _ = args(i)
			portCase(t, rec, im, "out=right", left, right, 4, key, right, 8)
			mem := golden.Place[uint32](i, 192)
			golden.Fill(rng, mem)
			portCase(t, rec, im, "overlap", (*[64]uint32)(mem[i:]), (*[64]uint32)(mem[64+i:]), 4, key, (*[64]uint32)(mem[32+3*i:]), 8)
			key = (*[8]uint32)(mem[8*i:])
			portCase(t, rec, im, "out=key", left, right, 4, key, (*[64]uint32)(mem[7*i:]), 8)
			left, right, _, _ = args(i)
			out := (*[64]uint32)(golden.Off[uint32](4*i, 64))
			portCase(t, rec, im, "offset", left, right, 4, &refIV, out, 8)
		}
	})
}

func BenchmarkPort(b *testing.B) {
	var left, right, out [64]uint32
	rng := golden.NewRand(1)
	golden.Fill(rng, left[:])
	golden.Fill(rng, right[:])
	golden.Bench(b, impls, "eight", 512, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&left, &right, 4, &refIV, &out, 8)
		}
	})
	golden.Ref(b, "go", "eight", 512, func(N int) {
		var block, tmp [16]uint32
		for i := 0; i < N; i++ {
			for j := 0; j < 8; j++ {
				block = [16]uint32{
					left[j], left[8+j], left[16+j], left[24+j], left[32+j], left[40+j], left[48+j], left[56+j],
					right[j], right[8+j], right[16+j], right[24+j], right[32+j], right[40+j], right[48+j], right[56+j],
				}
				refUnrolled(&refIV, &block, 0, 64, 4, &tmp)
				out[j], out[8+j], out[16+j], out[24+j] = tmp[0], tmp[1], tmp[2], tmp[3]
				out[32+j], out[40+j], out[48+j], out[56+j] = tmp[4], tmp[5], tmp[6], tmp[7]
			}
		}
	})
}
