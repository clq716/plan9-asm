//go:build arm64 || plan9_record

package delta

import (
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(*[blockSize]int64, int64)

// refSub is the scalar definition.
func refSub(block *[blockSize]int64, value int64) {
	for i := range block {
		block[i] -= value
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for k := 0; k < 64; k++ {
			block := golden.New[[blockSize]int64](k)
			value := []int64{0, 1, -1, -1 << 63, 1<<63 - 1, 0x01020304}[k/2%6]
			if k%4 < 2 {
				golden.Fill(rng, block[:])
				value = int64(rng.Uint64())
			} else {
				golden.FillEdge(rng, block[:])
			}
			want := *block
			refSub(&want, value)
			c := rec.Case(im.Name, fmt.Sprint("g", k/4), block, value)
			im.Fn(block, value)
			if d := golden.Diff(block[:], want[:]); d != "" {
				t.Fatalf("%s k=%d value=%d: %s", im.Name, k, value, d)
			}
			c.Out(block)
		}
	})
}

func BenchmarkPort(b *testing.B) {
	block := new([blockSize]int64)
	golden.Fill(golden.NewRand(1), block[:])
	golden.Bench(b, impls, "block", 8*blockSize, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(block, int64(i))
		}
	})
	golden.Ref(b, "go", "block", 8*blockSize, func(N int) {
		for i := 0; i < N; i++ {
			refSub(block, int64(i))
		}
	})
}
