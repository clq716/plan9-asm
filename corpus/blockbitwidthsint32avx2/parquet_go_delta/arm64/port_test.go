//go:build arm64 || plan9_record

package delta

import (
	"fmt"
	"math/bits"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(*[numMiniBlocks]byte, *[blockSize]int32)

// refWidths is the scalar definition.
func refWidths(bitWidths *[numMiniBlocks]byte, block *[blockSize]int32) {
	for g := range bitWidths {
		m := uint32(0)
		for _, v := range block[g*32 : g*32+32] {
			m = max(m, uint32(v))
		}
		bitWidths[g] = byte(bits.Len32(m))
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		run := func(group string, k int, fill func(s []int32)) {
			t.Helper()
			block := golden.New[[blockSize]int32](k)
			fill(block[:])
			var want [numMiniBlocks]byte
			refWidths(&want, block)
			got := golden.New[[numMiniBlocks]byte](k + k/2)
			c := rec.Case(im.Name, group, block)
			im.Fn(got, block)
			if *got != want {
				t.Fatalf("%s %s k=%d: got %v want %v", im.Name, group, k, *got, want)
			}
			c.Out(got)
		}
		// One non-zero element at every position, its width cycling through 1..32.
		for at := 0; at < blockSize; at++ {
			for j := 0; j < 4; j++ {
				run(fmt.Sprint("single ", at/8), at+j, func(s []int32) {
					clear(s)
					s[at] = int32(1 << ((at + 9*j) % 32))
				})
			}
		}
		// Every width in every group, all elements used, groups of different width.
		for w := 0; w <= 32; w++ {
			for k := 0; k < 4; k++ {
				run(fmt.Sprint("width ", w), k, func(s []int32) {
					for i := range s {
						s[i] = int32(rng.Uint64() & (1<<((w+i/32*(2*k+1))%33) - 1))
					}
				})
			}
		}
		for k := 0; k < 8; k++ {
			run("random", k, func(s []int32) { golden.Fill(rng, s) })
			run("edge", k, func(s []int32) { golden.FillEdge(rng, s) })
			run("equal", k, func(s []int32) {
				for i := range s {
					s[i] = []int32{0, 1, -1, -1 << 31, 1<<31 - 1, 255, 256, 65536}[k]
				}
			})
		}
	})
}

func BenchmarkPort(b *testing.B) {
	block := new([blockSize]int32)
	for i := range block {
		block[i] = 1 << uint(i%31)
	}
	widths := new([numMiniBlocks]byte)
	golden.Bench(b, impls, "block", 4*blockSize, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(widths, block)
		}
	})
	golden.Ref(b, "go", "block", 4*blockSize, func(N int) {
		for i := 0; i < N; i++ {
			refWidths(widths, block)
		}
	})
}
