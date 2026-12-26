//go:build arm64 || plan9_record

// Origin: refSet from segmentio/asm, sortedset/intersect.go (MIT-0).

package sortedset

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/bits"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(dst []byte, a []byte, b []byte) int

// refSet is intersectGeneric of segmentio/asm (sortedset/intersect.go).
func refSet(dst, a, b []byte) (k int) {
	const size = 16
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		itemA := a[i : i+size]
		itemB := b[j : j+size]
		switch bytes.Compare(itemA, itemB) {
		case 0:
			copy(dst[k:k+size], itemA)
			i += size
			j += size
			k += size
		case -1:
			i += size
		case 1:
			j += size
		}
	}
	return k
}

// refFast compares the items as numbers instead of calling bytes.Compare.
func refFast(dst, a, b []byte) (k int) {
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		x, y := a[i:i+16], b[j:j+16]
		ah, bh := binary.BigEndian.Uint64(x), binary.BigEndian.Uint64(y)
		if ah == bh {
			ah, bh = binary.BigEndian.Uint64(x[8:]), binary.BigEndian.Uint64(y[8:])
		}
		switch {
		case ah < bh:
			i += 16
		case ah > bh:
			j += 16
		default:
			*(*[16]byte)(dst[k:]) = [16]byte(x)
			i += 16
			j += 16
			k += 16
		}
	}
	return k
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
	want := make([]byte, len(a))
	want = want[:refSet(want, a, b)]
	for alias, dst := range [][]byte{golden.Place[byte](k/3, min(len(a), len(b))), a, b} {
		x, y := a, b
		if alias == 1 {
			dst = golden.Place[byte](k, len(a))
			copy(dst, a)
			x = dst
		} else if alias == 2 {
			dst = golden.Place[byte](k/2, len(b))
			copy(dst, b)
			y = dst
		}
		after := append([]byte(nil), dst...)
		copy(after, want)
		c := rec.Case(im.Name, group, a, b, alias)
		got := im.Fn(dst, x, y)
		if d := golden.Diff(dst, after); got != len(want) || d != "" { // nothing else is written
			t.Fatalf("%s %s k=%d alias=%d: got %d want %d, %s", im.Name, group, k, alias, got, len(want), d)
		}
		c.Out(got, dst)
	}
}

// TestPortInPlace has inputs and output in one buffer, as an intersection in place
// has them: dst is a or b or begins up to 40 bytes before both, and a and b may be
// parts of the same set. Only the result may be written.
func TestPortInPlace(t *testing.T) {
	rec := golden.Open(t, "inplace")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(3)
		for i := range 600 {
			na, nb, d := 1+rng.IntN(12), 1+rng.IntN(12), 0
			if i%3 > 0 {
				d = 1 + rng.IntN(40)
			}
			n := 40 + 16*(na+nb)
			buf := golden.Place[byte](i, n)
			golden.Fill(rng, buf)
			ia, ib := 40, 40+16*na
			if i%2 == 0 { // two parts of one set
				both := nb + rng.IntN(na+1)
				portSets(rng, buf[40:40+16*both], nil, 0)
				ia, ib = 40, 40+16*rng.IntN(both-nb+1)
				na = min(na, both)
				if i%4 == 0 {
					ia, ib, na, nb = ib, ia, nb, na
				}
			} else {
				portSets(rng, buf[ia:ib], buf[ib:], i%4)
			}
			to := min(ia, ib) - d
			if d == 0 {
				to = []int{ia, ib}[rng.IntN(2)]
			}
			want := append([]byte(nil), buf...)
			k := refSet(want[to:], want[ia:ia+16*na], want[ib:ib+16*nb])
			c := rec.Case(im.Name, fmt.Sprint("n", na), buf, ia, ib, na, nb, to)
			got := im.Fn(buf[to:to+16*min(na, nb)], buf[ia:ia+16*na], buf[ib:ib+16*nb])
			if diff := golden.Diff(buf, want); got != k || diff != "" {
				t.Fatalf("%s a=%d:%d b=%d:%d dst=%d: got %d want %d, %s", im.Name, ia, na, ib, nb, to, got, k, diff)
			}
			c.Out(got, buf)
		}
	})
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
