//go:build arm64 || plan9_record

package delta

import (
	"fmt"
	"math/bits"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(*[numMiniBlocks]byte, *[blockSize]int64)

// refWidths is the scalar definition.
func refWidths(bitWidths *[numMiniBlocks]byte, block *[blockSize]int64) {
	for g := range bitWidths {
		m := uint64(0)
		for _, v := range block[g*32 : g*32+32] {
			m = max(m, uint64(v))
		}
		bitWidths[g] = byte(bits.Len64(m))
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		run := func(group string, k int, fill func(s []int64)) {
			t.Helper()
			block := golden.New[[blockSize]int64](k)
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
		// One non-zero element at every position, its width cycling through 1..64.
		for at := 0; at < blockSize; at++ {
			for j := 0; j < 4; j++ {
				run(fmt.Sprint("single ", at/8), at+j, func(s []int64) {
					clear(s)
					s[at] = int64(1 << ((at + 17*j) % 64))
				})
			}
		}
		// Every width in every group, all elements used, groups of different width.
		for w := 0; w <= 64; w++ {
			for k := 0; k < 4; k++ {
				run(fmt.Sprint("width ", w), k, func(s []int64) {
					for i := range s {
						s[i] = int64(rng.Uint64() & (1<<((w+i/32*(2*k+1))%65) - 1))
					}
				})
			}
		}
		for k := 0; k < 8; k++ {
			run("random", k, func(s []int64) { golden.Fill(rng, s) })
			run("edge", k, func(s []int64) { golden.FillEdge(rng, s) })
			run("equal", k, func(s []int64) {
				for i := range s {
					s[i] = []int64{0, 1, -1, -1 << 63, 1<<63 - 1, 1<<32 - 1, 1 << 32, 1 << 31}[k]
				}
			})
		}
	})
}

func BenchmarkPort(b *testing.B) {
	block := new([blockSize]int64)
	for i := range block {
		block[i] = 1 << uint(i%63)
	}
	widths := new([numMiniBlocks]byte)
	golden.Bench(b, impls, "block", 8*blockSize, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(widths, block)
		}
	})
	golden.Ref(b, "go", "block", 8*blockSize, func(N int) {
		for i := 0; i < N; i++ {
			refWidths(widths, block)
		}
	})
}
