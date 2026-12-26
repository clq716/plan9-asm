//go:build arm64 || plan9_record

package jsonstring

import (
	"fmt"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(p unsafe.Pointer, n int, tables *nibbleTables) int

func refHit(b byte, t *nibbleTables) bool { return t.Lo[b&15]&t.Hi[b>>4] != 0 }

func refScanString(x []byte, t *nibbleTables) int {
	for _, b := range x {
		if refHit(b, t) {
			return 1
		}
	}
	return 0
}

// portTables returns the tables for a quote, a backslash and the control
// characters (k = 0), or random tables in which few or many bits agree.
func portTables(k int, rnd func() uint32) nibbleTables {
	var t nibbleTables
	for i := range t.Lo {
		switch k % 4 {
		case 0:
			t.Lo[i] = 1
		case 1: // one bit per nibble
			t.Lo[i], t.Hi[i] = 1<<(rnd()%8), 1<<(rnd()%8)
		case 2: // several bits
			t.Lo[i], t.Hi[i] = byte(rnd()&rnd()), byte(rnd()&rnd())
		case 3: // exactly one pair of nibbles agrees
			t.Lo[i], t.Hi[i] = 0x55, 0xaa
		}
	}
	switch k % 4 {
	case 0:
		t.Hi[0], t.Hi[1], t.Hi[2], t.Hi[5] = 1, 1, 2, 4
		t.Lo[2] |= 2
		t.Lo[12] |= 4
	case 3:
		t.Lo[rnd()%16] = 0x80 >> (rnd() % 4 * 2)
	}
	return t
}

func portClasses(tab *nibbleTables) (miss, hit []byte) {
	for v := 0; v < 256; v++ {
		if refHit(byte(v), tab) {
			hit = append(hit, byte(v))
		} else {
			miss = append(miss, byte(v))
		}
	}
	return miss, hit
}

func portCheck(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, x []byte, tab *nibbleTables) {
	t.Helper()
	p := golden.New[nibbleTables](len(x))
	*p = *tab
	want := refScanString(x, tab)
	c := rec.Case(im.Name, group, x, p)
	got := im.Fn(unsafe.Pointer(unsafe.SliceData(x)), len(x), p)
	if got != want {
		t.Fatalf("%s %s: got %d want %d for %x with %x", im.Name, group, got, want, x, *tab)
	}
	c.Out(got)
}

// TestPort uses strings without a hit, and the same strings with one hit.
func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(300, 383, 384, 385, 512, 1000)[32:] {
			for k := 0; k < 4; k++ {
				tab := portTables(k, rng.Uint32)
				miss, hit := portClasses(&tab)
				if len(miss) == 0 || len(hit) == 0 {
					continue
				}
				x := golden.Place[byte](n+k/2, n)
				for i := range x {
					x[i] = miss[rng.IntN(len(miss))]
				}
				portCheck(t, rec, im, fmt.Sprint("n", n), x, &tab)
				x[rng.IntN(n)] = hit[rng.IntN(len(hit))]
				portCheck(t, rec, im, fmt.Sprint("n", n), x, &tab)
			}
		}
	})
}

// TestPortPosition puts the only hit at every position.
func TestPortPosition(t *testing.T) {
	rec := golden.Open(t, "position")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(2)
		tab := portTables(0, rng.Uint32)
		_, hit := portClasses(&tab)
		for _, n := range []int{32, 33, 48, 64, 100, 127, 128, 191, 260} {
			for pos := 0; pos < n; pos++ {
				x := golden.Place[byte](pos, n)
				for i := range x {
					x[i] = 'x'
				}
				x[pos] = hit[pos%len(hit)]
				portCheck(t, rec, im, fmt.Sprint("n", n), x, &tab)
			}
		}
	})
}

// TestPortValue looks up every byte value in tables of all kinds.
func TestPortValue(t *testing.T) {
	rec := golden.Open(t, "value")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(3)
		for k := 0; k < 12; k++ {
			tab := portTables(k, rng.Uint32)
			for v := 0; v < 256; v++ {
				x := golden.Place[byte](v, 33+v%2*127)
				for i := range x {
					x[i] = byte(v)
				}
				portCheck(t, rec, im, fmt.Sprint("k", k), x, &tab)
			}
		}
	})
}

var portSink int

func BenchmarkPort(b *testing.B) {
	tab := portTables(0, nil)
	var need [256]bool
	for v := range need {
		need[v] = refHit(byte(v), &tab)
	}
	for _, n := range []int{32, 100, 1024, 65536} {
		x := make([]byte, n)
		for i := range x {
			x[i] = "The quick brown fox"[i%19]
		}
		p := unsafe.Pointer(&x[0])
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				portSink += fn(p, n, &tab)
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				for _, c := range x {
					if need[c] {
						portSink++
						break
					}
				}
			}
		})
	}
}
