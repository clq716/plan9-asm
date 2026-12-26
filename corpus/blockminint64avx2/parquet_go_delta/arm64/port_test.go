//go:build arm64 || plan9_record

package delta

import (
	"fmt"
	"math"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(block *[blockSize]int64) int64

func refBlockMin(block *[blockSize]int64) int64 {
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
		run := func(group string, k int, fill func(i int) int64) {
			t.Helper()
			block := golden.New[[blockSize]int64](k)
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
			run("random "+group, k, func(int) int64 { return int64(rng.Uint64()) })
			run("positive "+group, k, func(int) int64 { return 100 + int64(rng.IntN(1000)) }) // a stray zero would win
		}
		// Garbage in place of any vector is smaller than these.
		run("max", 0, func(int) int64 { return math.MaxInt64 })
		run("max", 1, func(int) int64 { return math.MaxInt64 })
		// The minimum at every position, for small, mixed-sign and extreme values.
		for at := 0; at < blockSize; at++ {
			for v, pair := range [][2]int64{{5, 4}, {0, -1}, {math.MaxInt64, math.MaxInt64 - 1}, {math.MaxInt64, math.MinInt64}} {
				run(fmt.Sprint("single ", at/16), at+v, func(i int) int64 {
					if i == at {
						return pair[1]
					}
					return pair[0]
				})
			}
		}
	})
}

var portSink int64

func BenchmarkPort(b *testing.B) {
	block := new([blockSize]int64)
	golden.Fill(golden.NewRand(1), block[:])
	golden.Bench(b, impls, "block", 8*blockSize, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			portSink += fn(block)
		}
	})
	golden.Ref(b, "go", "block", 8*blockSize, func(N int) {
		for i := 0; i < N; i++ {
			portSink += refBlockMin(block)
		}
	})
}
