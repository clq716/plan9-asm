//go:build arm64 || plan9_record

package sm3

import (
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(dig **[8]uint32)

func refTranspose(m *[8]*[8]uint32) {
	for i := range m {
		for j := 0; j < i; j++ {
			m[i][j], m[j][i] = m[j][i], m[i][j]
		}
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		do := func(group string, k int, m *[8]*[8]uint32) {
			var want [8][8]uint32
			var rows [8]*[8]uint32
			var args []any
			for i := range m {
				want[i] = *m[i]
				rows[i] = &want[i]
				args = append(args, m[i])
			}
			refTranspose(&rows)
			table := golden.New[[8]*[8]uint32](k)
			*table = *m
			c := rec.Case(im.Name, group, args...)
			im.Fn(&table[0])
			for i := range m {
				if *m[i] != want[i] {
					t.Fatalf("%s %s row %d: got %08x want %08x", im.Name, group, i, *m[i], want[i])
				}
			}
			if *table != *m {
				t.Fatalf("%s %s: the pointer table was changed", im.Name, group)
			}
			c.Out(args...)
		}
		for k := 0; k < 40; k++ {
			// rows next to inaccessible pages, in an order that has nothing to do with the addresses
			var m [8]*[8]uint32
			for _, i := range rng.Perm(8) {
				m[i] = golden.New[[8]uint32](k + i/2)
				golden.Fill(rng, m[i][:])
			}
			do("scattered", k, &m)
			rows := golden.New[[8][8]uint32](k)
			for i := range m {
				golden.Fill(rng, rows[i][:])
				m[i] = &rows[i]
			}
			do("contiguous", k, &m)
			for i := range m {
				m[i] = (*[8]uint32)(golden.Off[uint32](4*((i*3+k)%16), 8))
				golden.Fill(rng, m[i][:])
			}
			do("offset", k, &m)
		}
	})
}

func BenchmarkPort(b *testing.B) {
	// Several matrices, so that a call does not wait for the stores of the previous one.
	var rows [8][8][8]uint32
	var m [8][8]*[8]uint32
	rng := golden.NewRand(1)
	for k := range m {
		for i := range m[k] {
			golden.Fill(rng, rows[k][i][:])
			m[k][i] = &rows[k][i]
		}
	}
	golden.Bench(b, impls, "call", 256, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&m[i%8][0])
		}
	})
	golden.Ref(b, "go", "call", 256, func(N int) {
		for i := 0; i < N; i++ {
			refTranspose(&m[i%8])
		}
	})
}
