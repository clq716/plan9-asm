// The reference is Sum64 of the generic Go code of cespare/xxhash, xxhash.go and xxhash_other.go (MIT).

package xxhash

import (
	"encoding/binary"
	"fmt"
	"math/bits"
	"testing"

	upstream "plan9asm/amd64_arm64_opt/Sum64/linux_xxhash_and_5_more/upstream"
	"plan9asm/amd64_arm64_opt/internal/check"
)

type optFn = func(b []byte) uint64

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialSum64)},
	{Name: "opt", Fn: Sum64},
}

func refRound(v, lane uint64) uint64 {
	return bits.RotateLeft64(v+lane*prime2, 31) * prime1
}

func refMerge(h, v uint64) uint64 {
	return (h^refRound(0, v))*prime1 + prime4
}

func refSum64(b []byte) uint64 {
	n := uint64(len(b))
	h := prime5
	if len(b) >= 32 {
		p1, p2 := prime1, prime2
		v1, v2, v3, v4 := p1+p2, p2, uint64(0), -p1
		for len(b) >= 32 {
			v1 = refRound(v1, binary.LittleEndian.Uint64(b[0:8:len(b)]))
			v2 = refRound(v2, binary.LittleEndian.Uint64(b[8:16:len(b)]))
			v3 = refRound(v3, binary.LittleEndian.Uint64(b[16:24:len(b)]))
			v4 = refRound(v4, binary.LittleEndian.Uint64(b[24:32:len(b)]))
			b = b[32:len(b):len(b)]
		}
		h = bits.RotateLeft64(v1, 1) + bits.RotateLeft64(v2, 7) + bits.RotateLeft64(v3, 12) + bits.RotateLeft64(v4, 18)
		h = refMerge(h, v1)
		h = refMerge(h, v2)
		h = refMerge(h, v3)
		h = refMerge(h, v4)
	}
	h += n
	for ; len(b) >= 8; b = b[8:] {
		h ^= refRound(0, binary.LittleEndian.Uint64(b[:8]))
		h = bits.RotateLeft64(h, 27)*prime1 + prime4
	}
	if len(b) >= 4 {
		h ^= uint64(binary.LittleEndian.Uint32(b[:4])) * prime1
		h = bits.RotateLeft64(h, 23)*prime2 + prime3
		b = b[4:]
	}
	for ; len(b) > 0; b = b[1:] {
		h ^= uint64(b[0]) * prime5
		h = bits.RotateLeft64(h, 11) * prime1
	}
	h ^= h >> 33
	h *= prime2
	h ^= h >> 29
	h *= prime3
	h ^= h >> 32
	return h
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for _, n := range check.Lens(100, 127, 128, 129, 255, 256, 1000, 4096) {
			for k := 0; k < 6; k++ {
				b := check.Place[byte](k, n)
				if k >= 4 {
					b = check.Off[byte](2*k-5, n) // not aligned
				}
				check.Fill(rng, b)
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
		// the published digests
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
			b := []byte(v.in)
			c := rec.Case(im.Name, "known", b)
			if got := im.Fn(b); got != v.want {
				t.Fatalf("%s %q: %#x, want %#x", im.Name, v.in, got, v.want)
			}
			c.Out(v.want)
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	for _, n := range []int{8, 31, 64, 1024, 65536} {
		buf := make([]byte, n+8)
		check.Fill(check.NewRand(2), buf)
		check.Bench(b, impls, fmt.Sprint("n=", n), n, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(buf[:n])
			}
		})
		if n <= 64 {
			// chained: where the next input starts depends on the last digest
			check.Bench(b, impls, fmt.Sprint("chained n=", n), n, func(fn optFn, N int) {
				h := uint64(0)
				for i := 0; i < N; i++ {
					h = fn(buf[h&7:][:n])
				}
			})
		}
	}
	// keys of 1 to 40 bytes in turn, as in a hash table
	keys := make([][]byte, 64)
	rng := check.NewRand(7)
	for i := range keys {
		keys[i] = make([]byte, rng.IntN(40)+1)
		check.Fill(rng, keys[i])
	}
	check.Bench(b, impls, "keys 1-40", 20, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn(keys[i%len(keys)])
		}
	})
}
