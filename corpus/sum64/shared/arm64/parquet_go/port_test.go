//go:build arm64 || plan9_record

// Origin: refSum64 from cespare/xxhash, xxhash.go and xxhash_other.go (MIT).

package xxhash

import (
	"encoding/binary"
	"fmt"
	"math/bits"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(b []byte) uint64

const (
	portPrime1 uint64 = 0x9E3779B185EBCA87
	portPrime2 uint64 = 0xC2B2AE3D27D4EB4F
	portPrime3 uint64 = 0x165667B19E3779F9
	portPrime4 uint64 = 0x85EBCA77C2B2AE63
	portPrime5 uint64 = 0x27D4EB2F165667C5
)

func portRound(v, lane uint64) uint64 {
	return bits.RotateLeft64(v+lane*portPrime2, 31) * portPrime1
}

func portMerge(h, v uint64) uint64 {
	return (h^portRound(0, v))*portPrime1 + portPrime4
}

// refSum64 is Sum64 of the generic Go code of xxhash.
func refSum64(b []byte) uint64 {
	n := uint64(len(b))
	h := portPrime5
	if len(b) >= 32 {
		v1, v2, v3, v4 := portPrime1, portPrime2, uint64(0), uint64(0)
		v1 += portPrime2
		v4 -= portPrime1
		for len(b) >= 32 {
			v1 = portRound(v1, binary.LittleEndian.Uint64(b[0:8:len(b)]))
			v2 = portRound(v2, binary.LittleEndian.Uint64(b[8:16:len(b)]))
			v3 = portRound(v3, binary.LittleEndian.Uint64(b[16:24:len(b)]))
			v4 = portRound(v4, binary.LittleEndian.Uint64(b[24:32:len(b)]))
			b = b[32:len(b):len(b)]
		}
		h = bits.RotateLeft64(v1, 1) + bits.RotateLeft64(v2, 7) + bits.RotateLeft64(v3, 12) + bits.RotateLeft64(v4, 18)
		h = portMerge(h, v1)
		h = portMerge(h, v2)
		h = portMerge(h, v3)
		h = portMerge(h, v4)
	}
	h += n
	for ; len(b) >= 8; b = b[8:] {
		h ^= portRound(0, binary.LittleEndian.Uint64(b[:8]))
		h = bits.RotateLeft64(h, 27)*portPrime1 + portPrime4
	}
	if len(b) >= 4 {
		h ^= uint64(binary.LittleEndian.Uint32(b[:4])) * portPrime1
		h = bits.RotateLeft64(h, 23)*portPrime2 + portPrime3
		b = b[4:]
	}
	for ; len(b) > 0; b = b[1:] {
		h ^= uint64(b[0]) * portPrime5
		h = bits.RotateLeft64(h, 11) * portPrime1
	}
	h ^= h >> 33
	h *= portPrime2
	h ^= h >> 29
	h *= portPrime3
	h ^= h >> 32
	return h
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(200, 255, 256, 257, 1000, 4096) {
			for k := 0; k < 6; k++ {
				b := golden.Place[byte](k, n)
				if k >= 4 {
					b = golden.Off[byte](2*k-5, n) // not aligned
				}
				golden.Fill(rng, b)
				if k == 2 {
					for i := range b {
						b[i] = 0xff
					}
				}
				want := refSum64(b)
				c := rec.Case(im.Name, fmt.Sprint("n", n), b)
				got := im.Fn(b)
				if got != want {
					t.Fatalf("%s n=%d k=%d: %#x, want %#x", im.Name, n, k, got, want)
				}
				c.Out(got)
			}
		}
	})
}

// TestKnown checks the published digests of the original's test.
func TestKnown(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for _, v := range []struct {
			in   string
			want uint64
		}{
			{"", 0xef46db3751d8e999},
			{"a", 0xd24ec4f1a98c6e5b},
			{"as", 0x1c330fb2d66be179},
			{"asd", 0x631c37ce72a97393},
			{"asdf", 0x415872f599cea71e},
			{"Call me Ishmael. Some years ago--never mind how long precisely-", 0x02a2e85470d6fd96},
		} {
			if got, ref := im.Fn([]byte(v.in)), refSum64([]byte(v.in)); got != v.want || ref != v.want {
				t.Fatalf("%s %q: %#x, reference %#x, want %#x", im.Name, v.in, got, ref, v.want)
			}
		}
	})
}

var portSink uint64

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{4, 16, 63, 100, 1024, 65536} {
		buf := make([]byte, n)
		golden.Fill(golden.NewRand(2), buf)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				portSink += fn(buf)
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				portSink += refSum64(buf)
			}
		})
		if portOther != nil {
			golden.Ref(b, "asm:other", label, n, func(N int) {
				for i := 0; i < N; i++ {
					portSink += portOther(buf)
				}
			})
		}
	}
}
