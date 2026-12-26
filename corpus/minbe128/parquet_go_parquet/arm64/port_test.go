//go:build arm64 || plan9_record

package parquet

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(data [][16]byte) []byte

// refBest returns the position of the first smallest value.
func refBest(data [][16]byte) int {
	best := 0
	for i := range data {
		if bytes.Compare(data[i][:], data[best][:]) < 0 {
			best = i
		}
	}
	return best
}

// refGo is the plain Go version for the benchmark.
func refGo(data [][16]byte) []byte {
	if len(data) == 0 {
		return nil
	}
	best := 0
	hi, lo := binary.BigEndian.Uint64(data[0][:8]), binary.BigEndian.Uint64(data[0][8:])
	for i := 1; i < len(data); i++ {
		h := binary.BigEndian.Uint64(data[i][:8])
		if h < hi {
			best, hi, lo = i, h, binary.BigEndian.Uint64(data[i][8:])
		} else if h == hi {
			if l := binary.BigEndian.Uint64(data[i][8:]); l < lo {
				best, lo = i, l
			}
		}
	}
	return data[best][:]
}

// portLens has every short length and, after the first 13 to 16 values that are
// always compared in pairs, one or more groups of four and blocks of 128.
var portLens = append(golden.Lens(70, 127, 285, 290, 512, 530, 1024, 1550), golden.Lens(181)[158:]...)[1:]

const portKinds = 10

func portFill(rng *rand.Rand, d [][16]byte, k int) {
	base := [2]byte{0x7f, 0x80}
	at := rng.IntN(len(d))
	for i := range d {
		v := &d[i]
		switch k {
		default: // random
			binary.LittleEndian.PutUint64(v[:], rng.Uint64())
			binary.LittleEndian.PutUint64(v[8:], rng.Uint64())
		case 1, 2: // two upper halves around the sign bit, random or two lower halves
			copy(v[:], bytes.Repeat(base[rng.IntN(2):][:1], 8))
			if binary.LittleEndian.PutUint64(v[8:], rng.Uint64()); k == 2 {
				copy(v[8:], bytes.Repeat(base[rng.IntN(2):][:1], 8))
			}
		case 3: // all zero: nothing is larger than garbage, everything is equal
			*v = [16]byte{}
		case 4: // all ones
			copy(v[:], bytes.Repeat([]byte{0xff}, 16))
		case 5: // rising in the last bytes
			*v = [16]byte{14: byte(i >> 8), 15: byte(i)}
		case 6: // falling in the last bytes
			*v = [16]byte{14: byte((len(d) - i) >> 8), 15: byte(len(d) - i)}
		case 7: // one byte of one value decides
			*v = [16]byte{0: 1, 7: 1, 8: 1, 15: 1}
			if i == at {
				v[rng.IntN(16)] = 0x00
			}
		case 8: // one upper half that would be better with its bytes reversed
			copy(v[:8], []byte{0: 0x80, 7: 0x01})
			binary.LittleEndian.PutUint64(v[8:], rng.Uint64())
		}
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		check := func(group string, d [][16]byte) {
			t.Helper()
			for i := range d {
				d[i][9] = 0 // The AVX-512 path of the original ignores this byte.
			}
			want := d[refBest(d)][:]
			c := rec.Case(im.Name, group, d)
			got := im.Fn(d)
			if !bytes.Equal(got, want) {
				t.Fatalf("%s %s: got %x, want %x", im.Name, group, got, want)
			}
			c.Out(got, len(got), cap(got))
		}
		for _, n := range portLens {
			for k := 0; k < portKinds; k++ {
				d := golden.Place[[16]byte](k+n, n)
				portFill(rng, d, k)
				check(fmt.Sprint("n", n), d)
			}
		}
		// Three stretches of 512 values whose best halves are equal, better or worse.
		for k := 0; k < 81; k++ {
			d := golden.Place[[16]byte](k, 1500)
			for i := range d {
				d[i] = [16]byte{0: 9, 15: 9}
			}
			for part, x := 0, k; part < 3; part, x = part+1, x/4 {
				at := part*500 + rng.IntN(480)
				d[at] = [16]byte{0: 1 + byte(x&1), 15: 1 + byte(x>>1&1)}
				d[at+1+rng.IntN(15)] = [16]byte{0: 1 + byte(x&1), 15: 1 + byte(rng.IntN(2))}
			}
			check("blocks", d)
		}
		if got := im.Fn(nil); got != nil {
			t.Fatalf("%s: %x for nil", im.Name, got)
		}
		if got := im.Fn([][16]byte{}); got != nil {
			t.Fatalf("%s: %x for an empty slice", im.Name, got)
		}
	})
}

// TestPortPosition puts the smallest value at every index in turn.
func TestPortPosition(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for _, n := range []int{1, 2, 3, 5, 16, 17, 33, 71, 164, 168, 172, 176} {
			d := golden.Buf[[16]byte](n)
			for _, at := range []int{0, 15} {
				for i := range d {
					d[i] = [16]byte{0: 5, 15: 5}
				}
				for i := range d {
					d[i][at]--
					if got := im.Fn(d); &got[0] != &d[i][0] {
						t.Fatalf("%s n=%d: value at %d is missed, got %x", im.Name, n, i, got)
					}
					d[i][at] = 5
				}
			}
		}
	})
}

var portSink byte

func BenchmarkPort(b *testing.B) {
	for _, kind := range []string{"random", "decimal"} { // decimal: small numbers, all upper halves equal
		for _, n := range []int{2, 8, 64, 1024, 65536} {
			// Many different windows, so that branches are not learned by heart.
			d := make([][16]byte, max(2*n, 1<<15))
			rng := golden.NewRand(2)
			portFill(rng, d, 0)
			if kind == "decimal" {
				for i := range d {
					clear(d[i][:12])
				}
			}
			label := fmt.Sprint(kind, "/n=", n)
			golden.Bench(b, impls, label, 16*n, func(fn portFn, N int) {
				for i := 0; i < N; i++ {
					portSink += fn(d[i*n%(len(d)-n):][:n])[15]
				}
			})
			golden.Ref(b, "go", label, 16*n, func(N int) {
				for i := 0; i < N; i++ {
					portSink += refGo(d[i*n%(len(d)-n):][:n])[15]
				}
			})
		}
	}
}
