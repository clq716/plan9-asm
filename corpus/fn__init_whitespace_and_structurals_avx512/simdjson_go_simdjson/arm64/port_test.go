//go:build arm64 || plan9_record

package simdjson

import (
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(buf []byte, whitespace, structurals *uint64)

func refClasses(buf []byte) (whitespace, structurals uint64) {
	for i, b := range buf[:64] {
		switch b {
		case ' ', '\t', '\n', '\r':
			whitespace |= 1 << i
		case '{', '}', '[', ']', ',', ':':
			structurals |= 1 << i
		}
	}
	return whitespace, structurals
}

const refInteresting = " \t\n\r{}[],:"

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		k := 0
		check := func(group string, x []byte) {
			k++
			ws, st := golden.New[uint64](k), golden.New[uint64](k+1)
			c := rec.Case(im.Name, group, x)
			im.Fn(x, ws, st)
			if w, s := refClasses(x); *ws != w || *st != s {
				t.Fatalf("%s %s %q: got %#x, %#x want %#x, %#x", im.Name, group, x, *ws, *st, w, s)
			}
			c.Out(ws, st)
		}
		// every byte value at every position
		for v := 0; v < 256; v++ {
			x := golden.Place[byte](v, 64)
			for j := range x {
				x[j] = byte(v + j)
			}
			check("values", x)
		}
		// one interesting byte at every position, and one other byte among them
		for i := 0; i < 64; i++ {
			x, y := golden.Place[byte](i, 64), golden.Place[byte](i+1, 64)
			for j := range x {
				x[j] = 'a'
				y[j] = refInteresting[(i+j)%len(refInteresting)]
			}
			x[i], y[i] = y[i], x[i]
			check("one", x)
			check("other", y)
		}
		for i := 0; i < 400; i++ {
			x := golden.Place[byte](i, 64+i%3) // only the first 64 bytes count
			golden.Fill(rng, x)
			for j := range x {
				if rng.IntN(4) <= i%4 {
					x[j] = refInteresting[rng.IntN(len(refInteresting))]
				}
				if rng.IntN(8) == 0 { // near misses
					x[j] ^= 1 << rng.IntN(8)
				}
			}
			check(fmt.Sprint("random", i/20), x)
		}
	})
}

// tableClasses is the usual scalar code: a table of 256 classes.
var refTable = func() (t [256]uint8) {
	for i := range t {
		x := make([]byte, 64)
		x[0] = byte(i)
		w, s := refClasses(x)
		t[i] = uint8(w&1 | s&1<<1)
	}
	return t
}()

func tableClasses(buf []byte, whitespace, structurals *uint64) {
	var w, s uint64
	for _, b := range buf[:64] {
		c := uint64(refTable[b])
		w = w>>1 | c<<63
		s = s>>1 | c>>1<<63
	}
	*whitespace, *structurals = w, s
}

func TestTable(t *testing.T) {
	x := make([]byte, 64)
	golden.Fill(golden.NewRand(2), x)
	copy(x[5:], refInteresting)
	var w, s uint64
	tableClasses(x, &w, &s)
	if rw, rs := refClasses(x); w != rw || s != rs {
		t.Fatal(w, s, rw, rs)
	}
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	x := make([]byte, 64*64)
	for j := range x {
		x[j] = ' ' + byte(rng.IntN(95))
		if rng.IntN(4) == 0 {
			x[j] = refInteresting[rng.IntN(len(refInteresting))]
		}
	}
	var w, s uint64
	golden.Bench(b, impls, "block", 64, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(x[i%64*64:], &w, &s)
		}
	})
	golden.Ref(b, "go", "block", 64, func(N int) {
		for i := 0; i < N; i++ {
			tableClasses(x[i%64*64:], &w, &s)
		}
	})
}
