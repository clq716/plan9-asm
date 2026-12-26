//go:build arm64 || plan9_record

package highwayhash

import (
	"encoding/binary"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(state *[16]uint64, key []byte)

// portOther lists existing arm64 implementations for the benchmarks.
var portOther = map[string]portFn{}

// refInitialize follows the HighwayHash definition: mul0 and mul1 are digits of
// pi, v0 is mul0 xor key, v1 is mul1 xor the key with swapped word halves.
func refInitialize(s *[16]uint64, key []byte) {
	pi := [8]uint64{
		0xdbe6d5d5fe4cce2f, 0xa4093822299f31d0, 0x13198a2e03707344, 0x243f6a8885a308d3,
		0x3bd39e10cb0ef593, 0xc0acf169b5f18a8c, 0xbe5466cf34e90c6c, 0x452821e638d01377,
	}
	for i := range s {
		s[i] = pi[i%8]
		switch lo, hi := uint64(binary.LittleEndian.Uint32(key[i%4*8:])), uint64(binary.LittleEndian.Uint32(key[i%4*8+4:])); i / 4 {
		case 0:
			s[i] ^= hi<<32 | lo
		case 1:
			s[i] ^= lo<<32 | hi
		}
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for k := 0; k < 200; k++ {
			key := golden.Place[byte](k, 32)
			if k%4 >= 2 {
				key = golden.Off[byte](k/4%16, 32)
			}
			golden.Fill(rng, key)
			if k < 2 {
				clear(key)
			}
			st := golden.New[[16]uint64](k / 2) // full of garbage
			var want, quick [16]uint64
			refInitialize(&want, key)
			initializeGeneric(&quick, key)
			if want != quick {
				t.Fatal("references disagree")
			}
			c := rec.Case(im.Name, "key", key)
			im.Fn(st, key)
			if d := golden.Diff(st[:], want[:]); d != "" {
				t.Fatalf("%s k=%d: %s", im.Name, k, d)
			}
			c.Out(st)
		}
	})
}

func BenchmarkPort(b *testing.B) {
	var st [8][16]uint64
	key := make([]byte, 32)
	golden.Fill(golden.NewRand(2), key)
	golden.Bench(b, impls, "key", 32, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&st[i%8], key)
		}
	})
	golden.Ref(b, "go", "key", 32, func(N int) {
		for i := 0; i < N; i++ {
			initializeGeneric(&st[i%8], key)
		}
	})
	for who, fn := range portOther {
		golden.Ref(b, who, "key", 32, func(N int) {
			for i := 0; i < N; i++ {
				fn(&st[i%8], key)
			}
		})
	}
}
