package xxh32

import (
	"encoding/binary"
	"fmt"
	"math/bits"
	"testing"

	upstream "plan9asm/amd64_arm64_opt/ChecksumZero/upstream"
	"plan9asm/amd64_arm64_opt/internal/check"
)

type optFn = func(input []byte) uint32

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialChecksumZero)},
	{Name: "opt", Fn: ChecksumZero},
}

// ref is xxHash32 with seed 0, from its specification.
func ref(p []byte) uint32 {
	const p1, p2, p3, p4, p5 uint32 = 2654435761, 2246822519, 3266489917, 668265263, 374761393
	h, n := p5, uint32(len(p))
	if len(p) >= 16 {
		one, two := p1, p2
		v := [4]uint32{one + two, two, 0, -one}
		for ; len(p) >= 16; p = p[16:] {
			for i := range v {
				v[i] = bits.RotateLeft32(v[i]+binary.LittleEndian.Uint32(p[4*i:])*p2, 13) * p1
			}
		}
		h = bits.RotateLeft32(v[0], 1) + bits.RotateLeft32(v[1], 7) + bits.RotateLeft32(v[2], 12) + bits.RotateLeft32(v[3], 18)
	}
	h += n
	for ; len(p) >= 4; p = p[4:] {
		h = bits.RotateLeft32(h+binary.LittleEndian.Uint32(p)*p3, 17) * p4
	}
	for _, c := range p {
		h = bits.RotateLeft32(h+uint32(c)*p5, 11) * p1
	}
	h = (h ^ h>>15) * p2
	h = (h ^ h>>13) * p3
	return h ^ h>>16
}

func TestOpt(t *testing.T) {
	for s, want := range map[string]uint32{"": 0x02cc5d05, "a": 0x550d7456, "abc": 0x32d153ff, "Nobody inspects the spammish repetition": 0xe2293b2f} {
		if got := ref([]byte(s)); got != want {
			t.Fatalf("reference: %q: %08x want %08x", s, got, want)
		}
	}
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for _, n := range check.Lens(280, 511, 512, 513, 1000, 4096, 9999) {
			for k := range 4 {
				p := check.Place[byte](k, n)
				check.Fill(rng, p)
				if k == 0 {
					for i := range p {
						p[i] = 0xff
					}
				}
				r := rec.Case(im.Name, "sum", p)
				got := im.Fn(p)
				r.Out(got)
				if want := ref(p); got != want {
					t.Fatalf("%s n=%d: %08x want %08x", im.Name, n, got, want)
				}
			}
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	p := check.Off[byte](0, 1<<20+16)
	check.Fill(check.NewRand(1), p)
	for _, n := range []int{0, 2, 6, 10, 14, 16, 31, 32, 64, 100, 128, 160, 200, 256, 384, 512, 1024, 4096, 65536, 1 << 20} {
		check.Bench(b, impls, fmt.Sprintf("%dB", n), n, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(p[:n])
			}
		})
	}
	for _, n := range []int{256, 4096, 65536} {
		check.Bench(b, impls, fmt.Sprintf("%dB at an odd address", n), n, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(p[1:][:n])
			}
		})
	}
	// the result is needed before the next call
	for _, n := range []int{10, 64, 256} {
		check.Bench(b, impls, fmt.Sprintf("chained %dB", n), n, func(fn optFn, N int) {
			h := uint32(0)
			for i := 0; i < N; i++ {
				h = fn(p[h&1:][:n])
			}
		})
	}
	for _, m := range []int{16, 2048} {
		rng := check.NewRand(2)
		var ns [16384]int
		sum := 0
		for i := range ns {
			ns[i] = rng.IntN(m)
			sum += ns[i]
		}
		check.Bench(b, impls, fmt.Sprintf("random 0-%dB", m-1), sum/len(ns), func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(p[:ns[i%16384]])
			}
		})
	}
}
