//go:build arm64 || plan9_record

package ws

import (
	"bytes"
	"fmt"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(p []byte, key uint32)

// refCipherBytes is the definition: byte i is xored with byte i%4 of the key.
func refCipherBytes(p []byte, key uint32) {
	for i := range p {
		p[i] ^= byte(key >> (i % 4 * 8))
	}
}

// refCipherWords is the fastest plain Go version.
func refCipherWords(p []byte, key uint32) {
	if len(p) < 8 {
		return
	}
	w := unsafe.Slice((*uint64)(unsafe.Pointer(&p[0])), len(p)/8)
	k := uint64(key)<<32 | uint64(key)
	for i := range w {
		w[i] ^= k
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for n := 0; n <= 1024; n += 16 {
			for k := 0; k < 12; k++ {
				p := golden.Off[byte](k*5, n) // every alignment is valid
				if k < 4 {
					p = golden.Place[byte](k, n)
				}
				golden.Fill(rng, p)
				key := rng.Uint32()
				switch k {
				case 4:
					key = 0
				case 5:
					key = 0xffffffff
				case 6, 7, 8, 9: // only one byte of the key is set
					key = 0xa5 << (k - 6) * 8
				}
				want := bytes.Clone(p)
				refCipherBytes(want, key)
				c := rec.Case(im.Name, fmt.Sprint("n", n), p, key)
				im.Fn(p, key)
				if d := golden.Diff(p, want); d != "" {
					t.Fatalf("%s n=%d key=%#x: %s", im.Name, n, key, d)
				}
				c.Out(p)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{16, 48, 240, 1024, 16384} {
		// several buffers in turn, so that no call waits for the stores of the last one
		const bufs = 8
		var p [bufs][]byte
		for i := range p {
			p[i] = make([]byte, n)
			golden.Fill(golden.NewRand(1), p[i])
		}
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(p[i%bufs], 0x12345678)
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				refCipherWords(p[i%bufs], 0x12345678)
			}
		})
		if portOther != nil {
			golden.Ref(b, "asm:other", label, n, func(N int) {
				for i := 0; i < N; i++ {
					portOther(p[i%bufs], 0x12345678)
				}
			})
		}
	}
}
