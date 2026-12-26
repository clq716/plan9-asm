//go:build arm64 || plan9_record

package sm3

import (
	"encoding/binary"
	"fmt"
	"testing"
	"unsafe"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(dig *uint32, p *byte)

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		do := func(group string, dig []uint32, p []byte) {
			var want [256]byte
			for i, x := range dig {
				binary.BigEndian.PutUint32(want[4*i:], x)
			}
			c := rec.Case(im.Name, group, dig)
			im.Fn(&dig[0], &p[0])
			if d := golden.Diff(p, want[:]); d != "" {
				t.Fatalf("%s %s: %s", im.Name, group, d)
			}
			c.Out(p)
		}
		for k := 0; k < 40; k++ {
			dig := golden.Place[uint32](k, 64)
			golden.Fill(rng, dig)
			do(fmt.Sprint("random", k%4), dig, golden.Place[byte](k/2, 256))
		}
		for i := 0; i < 256; i += 5 { // a single one-bit
			dig := golden.Place[uint32](i, 64)
			clear(dig)
			dig[i/4] = 1 << (8*(i%4) + i/4%8)
			do("onebit", dig, golden.Place[byte](i, 256))
		}
		for i := 0; i < 32; i++ {
			dig := golden.Off[uint32](4*(i*7%16), 64)
			golden.Fill(rng, dig)
			do("offset", dig, golden.Off[byte](i, 256))
		}
		for i := 0; i <= 128; i += 3 { // overlap in both directions, and exact
			mem := golden.Place[uint32](i, 128)
			golden.Fill(rng, mem)
			bytes := unsafe.Slice((*byte)(unsafe.Pointer(&mem[0])), 512)
			do("overlap", mem[32:96], bytes[2*i:][:256])
			golden.Fill(rng, mem)
			do("inplace", mem[i/3:][:64], bytes[4*(i/3):][:256])
		}
	})
}

func BenchmarkPort(b *testing.B) {
	var dig [64]uint32
	var p [256]byte
	golden.Fill(golden.NewRand(1), dig[:])
	golden.Bench(b, impls, "call", 256, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&dig[0], &p[0])
		}
	})
	golden.Ref(b, "go", "call", 256, func(N int) {
		for i := 0; i < N; i++ {
			for j, x := range &dig {
				binary.BigEndian.PutUint32(p[4*j:4*j+4], x)
			}
		}
	})
}
