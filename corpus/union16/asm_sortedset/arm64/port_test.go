//go:build arm64 || plan9_record

// Origin: refSet from segmentio/asm, sortedset/union.go (MIT-0).

package sortedset

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/bits"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(dst []byte, a []byte, b []byte) (i, j, k int)

// refSet is unionGeneric of segmentio/asm (sortedset/union.go).
func refSet(dst, a, b []byte) (i, j, k int) {
	const size = 16
	i, j, k = 0, 0, 0
	for i < len(a) && j < len(b) {
		itemA := a[i : i+size]
		itemB := b[j : j+size]
		switch bytes.Compare(itemA, itemB) {
		case 0:
			copy(dst[k:k+size], itemA)
			i += size
			j += size
		case -1:
			copy(dst[k:k+size], itemA)
			i += size
		case 1:
			copy(dst[k:k+size], itemB)
			j += size
		}
		k += size
	}
	return i, j, k
}

// refFast compares the items as numbers instead of calling bytes.Compare.
func refFast(dst, a, b []byte) (i, j, k int) {
	i, j, k = 0, 0, 0
	for i < len(a) && j < len(b) {
		x, y := a[i:i+16], b[j:j+16]
		ah, bh := binary.BigEndian.Uint64(x), binary.BigEndian.Uint64(y)
		if ah == bh {
			ah, bh = binary.BigEndian.Uint64(x[8:]), binary.BigEndian.Uint64(y[8:])
		}
		switch {
		case ah < bh:
			*(*[16]byte)(dst[k:]) = [16]byte(x)
			i += 16
		case ah > bh:
			*(*[16]byte)(dst[k:]) = [16]byte(y)
			j += 16
		default:
			*(*[16]byte)(dst[k:]) = [16]byte(x)
			i += 16
			j += 16
		}
		k += 16
	}
	return i, j, k
}

// portSets draws ascending items and gives each to a, to b or to both, na items
// to a and nb to b.
func portSets(rng interface{ Uint64() uint64 }, a, b []byte, mode int) {
	hi, lo := rng.Uint64()>>1, rng.Uint64()
	put := func(s []byte) []byte {
		binary.BigEndian.PutUint64(s, hi)
		binary.BigEndian.PutUint64(s[8:], lo)
		return s[16:]
	}
	for len(a) > 0 || len(b) > 0 {
		r := rng.Uint64() >> 40
		who := r % 3
		switch mode {
		case 1: // the sets are equal at first, then disjoint
			if len(a) > 80 {
				who = 2
			}
		case 2: // long runs of one side
			who = r >> 4 % 64 / 63
			if r>>10%64 > 56 {
				who = 2
			}
			if hi>>uint(r>>16%4)&1 != 0 {
				who = 1
			}
		}
		if len(a) > 0 && who != 1 {
			a = put(a)
		}
		if len(b) > 0 && who != 0 {
			b = put(b)
		}
		if mode == 3 && r>>12&3 == 0 {
			continue // repeat the item
		}
		// The next item differs in any one of the 16 bytes, mostly in the last ones.
		at := r >> 14 % 16
		if at > 8 && r>>20&7 != 0 {
			at -= 8
		}
		var c uint64
		if at < 8 {
			lo, c = bits.Add64(lo, 1<<(8*at), 0)
			hi += c
		} else {
			hi += 1 << (8 * (at - 8))
		}
		if hi>>62 == 3 { // stay below the end of the range
			hi >>= 1
			hi &= 1<<61 - 1
		}
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for na := 1; na <= 14; na++ {
			for k := 0; k < 60; k++ {
				nb := 1 + rng.IntN(14)
				if k%16 == 0 {
					nb += rng.IntN(60)
				}
				a, b := golden.Place[byte](k, 16*na), golden.Place[byte](k/2, 16*nb)
				if k%5 == 4 { // not sorted, few different values
					for _, s := range [][]byte{a, b} {
						golden.Fill(rng, s)
						for i := range s {
							s[i] = byte(int8(s[i]) >> 7 & -(int8(i&7) >> 2))
						}
					}
				} else {
					portSets(rng, a, b, k%5)
				}
				portCheck(t, rec, im, fmt.Sprint("n", na), a, b, k)
			}
		}
	})
}

func portCheck(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, a, b []byte, k int) {
	want := make([]byte, len(a)+len(b))
	wi, wj, wk := refSet(want, a, b)
	dst := golden.Place[byte](k/3, wk) // nothing may be written after the result
	c := rec.Case(im.Name, group, a, b)
	gi, gj, gk := im.Fn(dst, a, b)
	if gi != wi || gj != wj || gk != wk {
		t.Fatalf("%s %s k=%d: got %d %d %d want %d %d %d", im.Name, group, k, gi, gj, gk, wi, wj, wk)
	}
	if d := golden.Diff(dst, want[:wk]); d != "" {
		t.Fatalf("%s %s k=%d: %s", im.Name, group, k, d)
	}
	c.Out(gi, gj, gk, dst)
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{8, 64, 2048} {
		const pool = 32768 // enough for branches that nobody can learn
		dst := golden.Off[byte](0, 32*pool)
		x, y := golden.Off[byte](0, 16*pool), golden.Off[byte](0, 16*pool)
		rng := golden.NewRand(1)
		for i := 0; i < 16*pool; i += 16 * n {
			portSets(rng, x[i:i+16*n], y[i:i+16*n], 0)
		}
		label := fmt.Sprint("n=", n)
		run := func(fn portFn, N int) {
			for i, at := 0, 0; i < N; i++ {
				fn(dst, x[at:at+16*n], y[at:at+16*n])
				at = (at + 16*n) & (16*pool - 1)
			}
		}
		golden.Bench(b, impls, label, 32*n, run)
		golden.Ref(b, "go", label, 32*n, func(N int) { run(refFast, N) })
	}
}
