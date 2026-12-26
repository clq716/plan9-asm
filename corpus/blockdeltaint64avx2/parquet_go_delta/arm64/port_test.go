//go:build arm64 || plan9_record

package delta

import (
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(*[blockSize]int64, int64) int64

// refDelta is the scalar definition.
func refDelta(block *[blockSize]int64, lastValue int64) int64 {
	for i, v := range block {
		block[i], lastValue = v-lastValue, v
	}
	return lastValue
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		run := func(group string, k int, fill func(s []int64), last int64) {
			t.Helper()
			block := golden.New[[blockSize]int64](k)
			fill(block[:])
			want := *block
			wantLast := refDelta(&want, last)
			c := rec.Case(im.Name, group, block, last)
			got := im.Fn(block, last)
			if got != wantLast {
				t.Fatalf("%s %s k=%d: returned %d, want %d", im.Name, group, k, got, wantLast)
			}
			if d := golden.Diff(block[:], want[:]); d != "" {
				t.Fatalf("%s %s k=%d: %s", im.Name, group, k, d)
			}
			c.Out(block, got)
		}
		for k := 0; k < 32; k++ {
			group := fmt.Sprint("g", k/4)
			run("random "+group, k, func(s []int64) { golden.Fill(rng, s) }, int64(rng.Uint64()))
			run("edge "+group, k, func(s []int64) { golden.FillEdge(rng, s) }, []int64{0, -1, 1 << 62, -1 << 63, 1<<63 - 1}[k%5])
		}
		// One non-zero element at every position: exactly two differences change.
		for at := 0; at < blockSize; at++ {
			run(fmt.Sprint("single ", at/16), at, func(s []int64) {
				clear(s)
				s[at] = -1 << 63
			}, 0)
		}
		run("last only", 0, func(s []int64) { clear(s) }, -1<<31)
		run("last only", 1, func(s []int64) { clear(s) }, 0x123456789abcdef0)
	})
}

var sink int64

func BenchmarkPort(b *testing.B) {
	block := new([blockSize]int64)
	golden.Fill(golden.NewRand(1), block[:])
	golden.Bench(b, impls, "block", 8*blockSize, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			sink += fn(block, int64(i))
		}
	})
	golden.Ref(b, "go", "block", 8*blockSize, func(N int) {
		for i := 0; i < N; i++ {
			sink += refDelta(block, int64(i))
		}
	})
}
