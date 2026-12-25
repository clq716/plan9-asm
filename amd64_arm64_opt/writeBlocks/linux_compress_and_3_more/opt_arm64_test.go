// The reference is writeBlocks of the generic Go code of cespare/xxhash, xxhash_other.go (MIT).

package xxhash

import (
	"encoding/binary"
	"fmt"
	"math/bits"
	"testing"

	"plan9asm/amd64_arm64_opt/internal/check"
	upstream "plan9asm/amd64_arm64_opt/writeBlocks/linux_compress_and_3_more/upstream"
)

type optFn = func(d *Digest, b []byte) int

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialWriteBlocks)},
	{Name: "opt", Fn: writeBlocks},
}

func refRound(v, lane uint64) uint64 {
	p1, p2 := primes[0], primes[1]
	return bits.RotateLeft64(v+lane*p2, 31) * p1
}

func refBlocks(d *Digest, b []byte) int {
	n := len(b)
	v1, v2, v3, v4 := d.v1, d.v2, d.v3, d.v4
	for len(b) >= 32 {
		v1 = refRound(v1, binary.LittleEndian.Uint64(b[0:8:len(b)]))
		v2 = refRound(v2, binary.LittleEndian.Uint64(b[8:16:len(b)]))
		v3 = refRound(v3, binary.LittleEndian.Uint64(b[16:24:len(b)]))
		v4 = refRound(v4, binary.LittleEndian.Uint64(b[24:32:len(b)]))
		b = b[32:len(b):len(b)]
	}
	d.v1, d.v2, d.v3, d.v4 = v1, v2, v3, v4
	return n - len(b)
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for _, n := range check.Lens(200, 255, 256, 257, 1000, 4096) {
			if n < 32 { // the callers pass at least one block
				continue
			}
			for k := 0; k < 6; k++ {
				b, d := check.Place[byte](k, n), check.New[Digest](k)
				if k >= 4 {
					b = check.Off[byte](k, n) // not aligned to 8 bytes
				}
				check.Fill(rng, b)
				check.Fill(rng, d.mem[:])
				d.v1, d.v2, d.v3, d.v4, d.total, d.n = rng.Uint64(), rng.Uint64(), rng.Uint64(), rng.Uint64(), rng.Uint64(), int(rng.Uint32())
				if k == 2 {
					for i := range b {
						b[i] = 0xff
					}
					d.v1, d.v2, d.v3, d.v4 = 1, ^uint64(0), 1<<63, 0
				}
				want := *d
				wn := refBlocks(&want, b)
				c := rec.Case(im.Name, fmt.Sprint("n", n), b)
				got := im.Fn(d, b)
				if got != wn || *d != want {
					t.Fatalf("%s n=%d k=%d: %d %x, want %d %x", im.Name, n, k, got, *d, wn, want)
				}
				c.Out(d, got)
			}
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	for _, n := range []int{32, 64, 256, 1024, 65536} {
		buf := make([]byte, n)
		check.Fill(check.NewRand(2), buf)
		var d Digest
		check.Bench(b, impls, fmt.Sprint("n=", n), n, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(&d, buf)
			}
		})
	}
}
