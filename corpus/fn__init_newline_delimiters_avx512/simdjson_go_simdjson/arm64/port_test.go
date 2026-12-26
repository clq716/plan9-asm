//go:build arm64 || plan9_record

package simdjson

import (
	"encoding/binary"
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(raw []byte, quoteMask uint64) uint64

func refNewlines(raw []byte, quoteMask uint64) (mask uint64) {
	for i, b := range raw[:64] {
		if b == '\n' && quoteMask>>i&1 == 0 {
			mask |= 1 << i
		}
	}
	return mask
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		check := func(group string, x []byte, quoteMask uint64) {
			c := rec.Case(im.Name, group, x, quoteMask)
			got := im.Fn(x, quoteMask)
			if want := refNewlines(x, quoteMask); got != want {
				t.Fatalf("%s %s: got %#x want %#x (%q, %#x)", im.Name, group, got, want, x, quoteMask)
			}
			c.Out(got)
		}
		// one newline at every position, alone and as the only other byte
		for i := 0; i < 64; i++ {
			for k := 0; k < 2; k++ {
				x := golden.Place[byte](k, 64)
				for j := range x {
					x[j] = '\n' ^ byte(1-k)<<(j%8)
				}
				x[i] = '\n' ^ byte(k)<<(i%8)
				check(fmt.Sprint("one", k), x, 0)
				check(fmt.Sprint("one quoted", k), x, 1<<i)
			}
		}
		// every byte value at every position modulo 64
		for v := 0; v < 256; v += 4 {
			x := golden.Place[byte](v/4, 64)
			for j := range x {
				x[j] = byte(v + j)
			}
			check("values", x, 0)
		}
		for i := 0; i < 400; i++ {
			// a longer slice: only the first 64 bytes count
			x := golden.Place[byte](i, 64+i%3)
			golden.Fill(rng, x)
			for j := range x {
				if rng.IntN(4) <= i%4 {
					x[j] = '\n'
				}
			}
			q := rng.Uint64()
			if i%8 > 4 {
				q &= rng.Uint64()
			}
			check(fmt.Sprint("random", i/20), x, q)
		}
	})
}

// swarNewlines finds eight bytes at a time.
func swarNewlines(raw []byte, quoteMask uint64) (mask uint64) {
	raw = raw[:64]
	for i := 56; i >= 0; i -= 8 {
		const low = 0x7f7f7f7f7f7f7f7f
		x := binary.LittleEndian.Uint64(raw[i:]) ^ 0x0a0a0a0a0a0a0a0a
		x = ^(x&low + low | x | low) >> 7
		mask = mask<<8 | x*0x0102040810204080>>56
	}
	return mask &^ quoteMask
}

func TestSwar(t *testing.T) {
	rng := golden.NewRand(2)
	x := make([]byte, 64)
	for i := 0; i < 100; i++ {
		for j := range x {
			x[j] = byte(rng.IntN(12))
		}
		if q := rng.Uint64(); swarNewlines(x, q) != refNewlines(x, q) {
			t.Fatal(x)
		}
	}
}

var portSink uint64

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	for _, div := range []int{4, 64} {
		x := make([]byte, 64*64)
		for j := range x {
			x[j] = ' ' + byte(rng.IntN(90))
			if rng.IntN(div) == 0 {
				x[j] = '\n'
			}
		}
		label := fmt.Sprint("1in=", div)
		golden.Bench(b, impls, label, 64, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				portSink += fn(x[i%64*64:], 1<<13)
			}
		})
		golden.Ref(b, "go", label, 64, func(N int) {
			for i := 0; i < N; i++ {
				portSink += swarNewlines(x[i%64*64:], 1<<13)
			}
		})
		golden.Ref(b, "go-bytes", label, 64, func(N int) {
			for i := 0; i < N; i++ {
				portSink += refNewlines(x[i%64*64:], 1<<13)
			}
		})
	}
}
