//go:build arm64 || plan9_record

package delta

import (
	"fmt"
	"math"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(block *[blockSize]int32) int32

func refBlockMin(block *[blockSize]int32) int32 {
	m := block[0]
	for _, v := range block[1:] {
		if v < m {
			m = v
		}
	}
	return m
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		run := func(group string, k int, fill func(i int) int32) {
			t.Helper()
			block := golden.New[[blockSize]int32](k)
			for i := range block {
				block[i] = fill(i)
			}
			want := refBlockMin(block)
			c := rec.Case(im.Name, group, block)
			got := im.Fn(block)
			if got != want {
				t.Fatalf("%s %s k=%d: got %d, want %d", im.Name, group, k, got, want)
			}
			c.Out(got)
		}
		for k := 0; k < 32; k++ {
			group := fmt.Sprint("g", k/4)
			run("random "+group, k, func(int) int32 { return int32(rng.Uint32()) })
			run("positive "+group, k, func(int) int32 { return 100 + int32(rng.IntN(1000)) }) // a stray zero would win
		}
		// Garbage in place of any vector is smaller than these.
		run("max", 0, func(int) int32 { return math.MaxInt32 })
		run("max", 1, func(int) int32 { return math.MaxInt32 })
		// The minimum at every position, for small, mixed-sign and extreme values.
		for at := 0; at < blockSize; at++ {
			for v, pair := range [][2]int32{{5, 4}, {0, -1}, {math.MaxInt32, math.MaxInt32 - 1}, {math.MaxInt32, math.MinInt32}} {
				run(fmt.Sprint("single ", at/16), at+v, func(i int) int32 {
					if i == at {
						return pair[1]
					}
					return pair[0]
				})
			}
		}
	})
}

var portSink int32

func BenchmarkPort(b *testing.B) {
	block := new([blockSize]int32)
	golden.Fill(golden.NewRand(1), block[:])
	golden.Bench(b, impls, "block", 4*blockSize, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			portSink += fn(block)
		}
	})
	golden.Ref(b, "go", "block", 4*blockSize, func(N int) {
		for i := 0; i < N; i++ {
			portSink += refBlockMin(block)
		}
	})
}
