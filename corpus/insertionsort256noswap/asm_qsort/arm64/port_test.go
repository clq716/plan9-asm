//go:build arm64 || plan9_record

// Origin: refSort from segmentio/asm, qsort/sort32.go (MIT-0).

package qsort

import (
	"fmt"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portItem = struct {
	a uint64
	b uint64
	c uint64
	d uint64
}

type portFn = func(data []portItem, base int, swap func(int, int))

const portFields = 4

// portWords returns the items as fields, most significant first.
func portWords(s []portItem) []uint64 {
	return unsafe.Slice((*uint64)(unsafe.Pointer(unsafe.SliceData(s))), len(s)*portFields)
}

func refLess(a, b *portItem) bool {
	if a.a != b.a {
		return a.a < b.a
	}
	if a.b != b.b {
		return a.b < b.b
	}
	if a.c != b.c {
		return a.c < b.c
	}
	return a.d < b.d
}

// refSort is insertionsort256 of segmentio/asm (qsort/sort32.go) without swap.
func refSort(data []portItem) {
	for i := 1; i < len(data); i++ {
		item := data[i]
		for j := i; j > 0 && refLess(&item, &data[j-1]); j-- {
			data[j], data[j-1] = data[j-1], data[j]
		}
	}
}

// refFast keeps the item in a variable until its place is known.
func refFast(data []portItem) {
	for i := 1; i < len(data); i++ {
		item := data[i]
		j := i
		for ; j > 0 && refLess(&item, &data[j-1]); j-- {
			data[j] = data[j-1]
		}
		data[j] = item
	}
}

func portFill(rng interface{ Uint64() uint64 }, s []portItem, mode int) {
	w := portWords(s)
	for i := range w {
		r := rng.Uint64()
		switch mode {
		case 0, 3, 4:
			w[i] = r
		case 1: // 0, 1, 1<<63, 1<<63 + 1
			w[i] = r>>40&1 | r>>41<<63
		case 2: // equal up to one field
			w[i] = 1 << 63
			if i%portFields == int(r>>50%portFields) {
				w[i] = r>>30%5 - 2
			}
		case 5: // the first fields are always equal
			w[i] = 7
			if i%portFields == portFields-1 {
				w[i] = r
			}
		}
	}
	if mode == 3 || mode == 4 { // almost sorted, up or down
		refSort(s)
		if n := len(s); n > 2 {
			i := int(rng.Uint64() % uint64(n))
			s[i], s[n/2] = s[n/2], s[i]
			for i := 0; mode == 4 && i < n/2; i++ {
				s[i], s[n-1-i] = s[n-1-i], s[i]
			}
		}
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		swap := func(i, j int) { t.Fatalf("%s: swap was called", im.Name) }
		for _, n := range golden.Lens(34, 63, 64) {
			for mode := 0; mode < 6; mode++ {
				for k := 0; k < 3; k++ {
					data := golden.Place[portItem](k, n)
					portFill(rng, data, mode)
					want := append([]portItem(nil), data...)
					refSort(want)
					c := rec.Case(im.Name, fmt.Sprint("n", n), data)
					im.Fn(data, k, swap)
					if d := golden.Diff(data, want); d != "" {
						t.Fatalf("%s n=%d mode=%d: %s", im.Name, n, mode, d)
					}
					c.Out(data)
				}
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	const pool = 16384
	for _, mode := range []struct {
		name string
		id   int
	}{{"random", 0}, {"prefix", 5}} {
		src := make([]portItem, pool)
		portFill(golden.NewRand(1), src, mode.id)
		for _, n := range []int{4, 16, 32} {
			data := golden.Off[portItem](0, 8*n)
			label := fmt.Sprintf("%s/n=%d", mode.name, n)
			// Copying n items is part of the measured time.
			run := func(fn func([]portItem), N int) {
				for i, at := 0, 0; i < N; i++ {
					d := data[i%8*n:][:n]
					copy(d, src[at:at+n])
					fn(d)
					at = (at + n) & (pool - 1)
				}
			}
			golden.Bench(b, impls, label, n*8*portFields, func(fn portFn, N int) {
				run(func(d []portItem) { fn(d, 0, nil) }, N)
			})
			golden.Ref(b, "go", label, n*8*portFields, func(N int) { run(refFast, N) })
		}
	}
}
