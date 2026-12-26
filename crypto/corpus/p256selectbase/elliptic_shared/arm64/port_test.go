//go:build arm64 || plan9_record

package elliptic

import (
	"crypto/subtle"
	"fmt"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(point, table []uint64, idx int)

// portUpstream is the arm64 assembly of an old Go release (arm64 only).
var portUpstream portFn

func refSelect(table []uint64, idx int) (p [8]uint64) {
	if i := uint32(idx); i >= 1 && i <= 64 {
		copy(p[:], table[8*(i-1):])
	}
	return p
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		var idxs []int
		for i := -5; i <= 70; i++ {
			idxs = append(idxs, i, i+1<<32, i-1<<40) // the high half of idx is ignored
		}
		for b := 6; b < 63; b++ {
			idxs = append(idxs, 1<<b, 1<<b+1+rng.IntN(64), 1<<b-1)
		}
		for i := 0; i < 100; i++ {
			idxs = append(idxs, int(rng.Uint64()))
		}
		for k, idx := range idxs {
			table, point := golden.Place[uint64](k, 512), golden.Place[uint64](k/2, 8)
			golden.Fill(rng, table)
			want := refSelect(table, idx)
			c := rec.Case(im.Name, fmt.Sprint("k", k/10), table, idx)
			im.Fn(point, table, idx)
			c.Out(point)
			if d := golden.Diff(point, want[:]); d != "" {
				t.Fatalf("%s idx=%#x: %s", im.Name, idx, d)
			}
		}
		// the result may overwrite any part of the table
		table := golden.Place[uint64](0, 512)
		for i := 0; i < 64; i++ {
			golden.Fill(rng, table)
			want := refSelect(table, i+1)
			im.Fn(table[8*i:], table, i+1)
			if d := golden.Diff(table[8*i:8*i+8], want[:]); d != "" {
				t.Fatalf("%s: aliased: %s", im.Name, d)
			}
		}
	})
}

// portSelect is a plain Go version that also reads every entry.
func portSelect(point, table []uint64, idx int) {
	var a0, a1, a2, a3, a4, a5, a6, a7 uint64
	table = table[:512]
	for i := 0; i < 64; i++ {
		m := -uint64(subtle.ConstantTimeEq(int32(i+1), int32(idx)))
		e := (*[8]uint64)(table[8*i : 8*i+8])
		a0 |= e[0] & m
		a1 |= e[1] & m
		a2 |= e[2] & m
		a3 |= e[3] & m
		a4 |= e[4] & m
		a5 |= e[5] & m
		a6 |= e[6] & m
		a7 |= e[7] & m
	}
	*(*[8]uint64)(point) = [8]uint64{a0, a1, a2, a3, a4, a5, a6, a7}
}

func BenchmarkPort(b *testing.B) {
	r := golden.NewRand(3)
	table := make([]uint64, 520)
	for i := range table {
		table[i] = r.Uint64()
	}
	point := make([]uint64, 8)
	for _, off := range []int{0, 1} { // Go aligns such a table to 8 bytes only
		label := fmt.Sprint("table+", 8*off)
		tab := table[off:]
		run := func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(point, tab, i&63+1)
			}
		}
		golden.Bench(b, impls, label, 4096, run)
		golden.Ref(b, "go", label, 4096, func(N int) { run(portSelect, N) })
		if portUpstream != nil {
			golden.Ref(b, "asm:go1.16", label, 4096, func(N int) { run(portUpstream, N) })
		}
	}
}
