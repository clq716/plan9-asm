//go:build arm64 || plan9_record

// Origin: refBlocks from cespare/xxhash, xxhash_other.go (MIT).

package xxhash

import (
	"encoding/binary"
	"fmt"
	"math/bits"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(x *xxh, b []byte) []byte

const (
	portPrime1 uint64 = 0x9E3779B185EBCA87
	portPrime2 uint64 = 0xC2B2AE3D27D4EB4F
)

func portRound(v, lane uint64) uint64 {
	return bits.RotateLeft64(v+lane*portPrime2, 31) * portPrime1
}

// refBlocks is writeBlocks of the generic Go code of xxhash.
func refBlocks(d *xxh, b []byte) int {
	n := len(b)
	v1, v2, v3, v4 := d.v1, d.v2, d.v3, d.v4
	for len(b) >= 32 {
		v1 = portRound(v1, binary.LittleEndian.Uint64(b[0:8:len(b)]))
		v2 = portRound(v2, binary.LittleEndian.Uint64(b[8:16:len(b)]))
		v3 = portRound(v3, binary.LittleEndian.Uint64(b[16:24:len(b)]))
		v4 = portRound(v4, binary.LittleEndian.Uint64(b[24:32:len(b)]))
		b = b[32:len(b):len(b)]
	}
	d.v1, d.v2, d.v3, d.v4 = v1, v2, v3, v4
	return n - len(b)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(200, 255, 256, 257, 1000, 4096) {
			if n < 32 {
				continue
			}
			for k := 0; k < 6; k++ {
				b, d := golden.Place[byte](k, n), golden.New[xxh](k)
				if k >= 4 {
					b = golden.Off[byte](k, n) // not aligned to 8 bytes
				}
				golden.Fill(rng, b)
				*d = xxh{rng.Uint64(), rng.Uint64(), rng.Uint64(), rng.Uint64()}
				if k == 2 {
					for i := range b {
						b[i] = 0xff
					}
					*d = xxh{1, ^uint64(0), 1 << 63, 0}
				}
				want := *d
				consumed := refBlocks(&want, b)
				c := rec.Case(im.Name, fmt.Sprint("n", n), b, d)
				rest := im.Fn(d, b)
				base := consumed // offset of the rest in b
				if consumed == n {
					base = 0 // an empty rest keeps the base of b
				}
				got := int(uintptr(unsafe.Pointer(unsafe.SliceData(rest))) - uintptr(unsafe.Pointer(unsafe.SliceData(b))))
				if got != base || len(rest) != n-consumed || cap(rest) != len(rest) || *d != want {
					t.Fatalf("%s n=%d k=%d: base+%d len %d cap %d %x, want base+%d len %d %x",
						im.Name, n, k, got, len(rest), cap(rest), *d, base, n-consumed, want)
				}
				c.Out(d, got, len(rest), cap(rest))
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{32, 64, 256, 1024, 65536} {
		buf := make([]byte, n)
		golden.Fill(golden.NewRand(2), buf)
		d := &xxh{1, 2, 3, 4}
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(d, buf)
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				refBlocks(d, buf)
			}
		})
	}
}
