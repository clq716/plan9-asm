//go:build arm64 || plan9_record

package simdjson

import (
	"encoding/binary"
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(buf []byte, prev *uint64) uint64

// refOddEnds counts the length of each sequence.
func refOddEnds(buf []byte, prev uint64) (mask, next uint64) {
	run := prev
	for i, b := range buf[:64] {
		if b == '\\' {
			run++
			continue
		}
		mask |= run & 1 << i
		run = 0
	}
	return mask, run & 1
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		k := 0
		check := func(group string, x []byte, prev uint64) {
			k++
			p := golden.New[uint64](k)
			*p = prev
			want, next := refOddEnds(x, prev)
			c := rec.Case(im.Name, group, x, p)
			got := im.Fn(x, p)
			if got != want || *p != next {
				t.Fatalf("%s %s %q prev=%d: got %#x, %d want %#x, %d", im.Name, group, x, prev, got, *p, want, next)
			}
			c.Out(got, p)
		}
		// one sequence of every length at every position
		for from := 0; from <= 64; from++ {
			for to := from; to <= 64; to += 1 + from%2*2 {
				x := golden.Place[byte](to, 64)
				for j := range x {
					x[j] = '\\' ^ 1<<(j%8)
				}
				for j := from; j < to; j++ {
					x[j] = '\\'
				}
				check(fmt.Sprint("run", from/8), x, uint64(to>>1&1))
			}
		}
		for i := 0; i < 600; i++ {
			x := golden.Place[byte](i, 64+i%3) // only the first 64 bytes count
			golden.Fill(rng, x)
			for j := range x {
				if rng.IntN(8) < i%8 {
					x[j] = '\\'
				}
			}
			check(fmt.Sprint("random", i/20), x, uint64(i>>3&1))
		}
	})
}

// swarOddEnds handles eight bytes at a time.
func swarOddEnds(buf []byte, prev *uint64) uint64 {
	buf = buf[:64]
	var b uint64
	for i := 56; i >= 0; i -= 8 {
		const m = 0x7f7f7f7f7f7f7f7f
		x := binary.LittleEndian.Uint64(buf[i:]) ^ 0x5c5c5c5c5c5c5c5c
		x = ^(x&m + m | x | m) >> 7
		b = b<<8 | x*0x0102040810204080>>56
	}
	if b == 0 {
		r := *prev
		*prev = 0
		return r
	}
	const odd = 0xaaaaaaaaaaaaaaaa
	start := b &^ *prev
	esc := (start<<1 | odd) - start ^ odd
	r := (esc ^ *prev) &^ b
	*prev = esc & b >> 63
	return r
}

func TestSwar(t *testing.T) {
	rng := golden.NewRand(2)
	x := make([]byte, 64)
	for i := 0; i < 500; i++ {
		golden.Fill(rng, x)
		for j := range x {
			if rng.IntN(8) < i%8 {
				x[j] = '\\'
			}
		}
		p := uint64(i >> 3 & 1)
		want, next := refOddEnds(x, p)
		if got := swarOddEnds(x, &p); got != want || p != next {
			t.Fatal(i, x)
		}
	}
}

var portSink uint64

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	for _, div := range []int{4, 1000} {
		x := make([]byte, 64*64)
		for j := range x {
			x[j] = ' ' + byte(rng.IntN(50))
			if rng.IntN(div) == 0 {
				x[j] = '\\'
			}
		}
		var prev uint64
		label := fmt.Sprint("1in=", div)
		golden.Bench(b, impls, label, 64, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				portSink += fn(x[i%64*64:], &prev)
			}
		})
		golden.Ref(b, "go", label, 64, func(N int) {
			for i := 0; i < N; i++ {
				portSink += swarOddEnds(x[i%64*64:], &prev)
			}
		})
	}
}
