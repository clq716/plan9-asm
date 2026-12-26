package hashtable

import (
	"encoding/binary"
	"fmt"
	"math/bits"
	"testing"

	upstream "plan9asm/crypto/corpus/aesbytesbatchgenhashstates/matrixone_hashtable/arm64/upstream"
	"plan9asm/crypto/internal/check"
)

type optFn = func(data *[]byte, states *[3]uint64, length int)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialAesBytesBatchGenHashStates)},
	{Name: "opt", Need: "aes", Fn: aesBytesBatchGenHashStates},
}

type block [2]uint64

func (a block) xor(b block) block { return block{a[0] ^ b[0], a[1] ^ b[1]} }

func load(b []byte) block {
	return block{binary.LittleEndian.Uint64(b), binary.LittleEndian.Uint64(b[8:])}
}

// table holds SubBytes and MixColumns of one byte in column order.
var table = func() (t [256]uint32) {
	set := func(p, s byte) {
		d := s<<1 ^ s>>7*0x1b
		t[p] = uint32(d) | uint32(s)<<8 | uint32(s)<<16 | uint32(d^s)<<24
	}
	set(0, 0x63)
	for p, q, first := byte(1), byte(1), true; p != 1 || first; first = false {
		p ^= p<<1 ^ p>>7*0x1b // times 3
		q ^= q << 1           // divided by 3
		q ^= q << 2
		q ^= q << 4
		q ^= q >> 7 * 9
		set(p, q^bits.RotateLeft8(q, 1)^bits.RotateLeft8(q, 2)^bits.RotateLeft8(q, 3)^bits.RotateLeft8(q, 4)^0x63)
	}
	return
}()

// round is SubBytes, ShiftRows and MixColumns (FIPS 197).
func round(x block) block {
	column := func(w0, w1, w2, w3 uint64) uint64 {
		return uint64(table[byte(w0)] ^ bits.RotateLeft32(table[byte(w1)], 8) ^ bits.RotateLeft32(table[byte(w2)], 16) ^ bits.RotateLeft32(table[byte(w3)], 24))
	}
	a, b := x[0], x[1]
	return block{column(a, a>>40, b>>16, b>>56) | column(a>>32, b>>8, b>>48, a>>24)<<32,
		column(b, b>>40, a>>16, a>>56) | column(b>>32, a>>8, a>>48, b>>24)<<32}
}

var pi = [8]block{{0x822233b93c11087c, 0xd2b32f4adde873da}, {0xae9c2fc7dd17bcdb, 0x859110441a1569fc}, {0x47087d794fffb5c9, 0xb7b6c8f565414445}, {0xfd260edabb308f8d, 0x3ddefc67bc565a13},
	{0xe4c1d50223544f10, 0xaf40e05725c3192b}, {0x281d8ab9a16382e9, 0xddc10c903b63a6cf}, {0x852d3ad603e8df72, 0xa6642b57d1011deb}, {0x5063d25a1cb7b6b9, 0xb2623e6241e8e46e}}

// reference hashes b[from:]; a key shorter than 16 bytes is read together with
// the bytes in front of it.
func reference(b []byte, from int) [3]uint64 {
	s, n := pi, len(b)-from
	absorb := func(lane, at int) {
		x := load(b[at:])
		s[lane], s[lane+4] = round(s[lane]).xor(x), round(s[lane+4]).xor(x)
	}
	at := from
	for ; len(b)-at > 64; at += 64 {
		for i := 0; i < 4; i++ {
			absorb(i, at+16*i)
		}
	}
	for i := 0; i < 3 && len(b)-at > 16; i++ {
		absorb(i, at)
		at += 16
	}
	absorb(3, len(b)-16)
	k := round(s[0]).xor(s[1])
	a := round(round(s[3]).xor(s[2]))
	for i := 0; i < 3; i++ {
		k = a.xor(k)
		a = round(k)
	}
	a = a.xor(k)
	c := round(round(s[4]).xor(s[7])).xor(round(s[5])).xor(s[6])
	return [3]uint64{a[0] ^ a[1] ^ uint64(n), c[0], c[1]}
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		run := func(group string, lens []int) {
			n := len(lens)
			keys, want := make([][]byte, n), make([][3]uint64, n)
			text := make([]byte, 0, 4096)
			for i, l := range lens {
				b := check.Place[byte](i+n, max(l, 16)) // an inaccessible page behind or in front of the key
				check.Fill(rng, b)
				from := max(16-l, 0)
				keys[i], want[i] = b[from:], reference(b, from)
				text = append(text, b...)
			}
			data, states := check.Place[[]byte](n, n), check.Place[[3]uint64](n/2, n)
			copy(data, keys)
			c := rec.Case(im.Name, group, lens, text)
			im.Fn(&data[0], &states[0], n)
			if d := check.Diff(states, want); d != "" {
				t.Fatalf("%s %s lengths %v: %s", im.Name, group, lens, d)
			}
			c.Out(states)
		}
		for l := 1; l <= 200; l++ { // every length: alone and in groups
			run("equal", []int{l, l, l, l, l, l, l, l, l}[:1+(l%3)*4])
		}
		for _, r := range [][2]int{{1, 16}, {16, 16}, {17, 64}, {49, 64}, {1, 64}, {16, 65}, {60, 70}, {1, 300}} { // ranges of lengths
			for n := 1; n <= 20; n++ {
				lens := make([]int, n)
				for i := range lens {
					lens[i] = r[0] + rng.IntN(r[1]-r[0]+1)
				}
				run(fmt.Sprint("mixed", r), lens)
			}
		}
		for at := 0; at < 12; at++ { // one key of another class at every place
			for _, other := range []int{16, 17, 33, 64, 65, 129} {
				for _, l := range []int{16, 40, 64} {
					lens := []int{l, l, l, l, l, l, l, l, l, l, l, l}
					lens[at] = other
					run("odd", lens)
				}
			}
		}
		for i := 0; i < 81; i++ { // four groups of four keys, every group of one class, and up to three more keys
			lens := make([]int, 16+i%4)
			for j := range lens {
				class, lo, hi := i, 16, 16
				for k := 0; k < j/4; k++ {
					class /= 3
				}
				if class%3 > 0 {
					lo, hi = []int{17, 65}[class%3-1], []int{64, 140}[class%3-1]
				}
				lens[j] = lo + rng.IntN(hi-lo+1)
			}
			run("classes", lens)
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	rng := check.NewRand(1)
	bench := func(label string, n, lo, hi int) {
		data, states, bytes := make([][]byte, n), make([][3]uint64, n), 0
		for i := range data {
			l := lo + rng.IntN(hi-lo+1)
			data[i] = make([]byte, l)
			bytes += l
		}
		check.Bench(b, impls, label, bytes, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(&data[0], &states[0], n)
			}
		})
	}
	bench("rows=8 len=64", 8, 64, 64)
	bench("rows=1 len=16", 1, 16, 16)
	bench("rows=3 len=40", 3, 40, 40)
	bench("rows=7 len=16", 7, 16, 16)
	bench("rows=7 len=16-64", 7, 16, 64)
	bench("rows=256 len=16", 256, 16, 16) // callers pad short keys to 16 bytes
	bench("rows=256 len=32", 256, 32, 32)
	bench("rows=256 len=64", 256, 64, 64)
	bench("rows=256 len=16-24", 256, 16, 24)
	bench("rows=256 len=16-64", 256, 16, 64)
	bench("rows=256 len=16-100", 256, 16, 100)
	bench("rows=256 len=200", 256, 200, 200)
	bench("rows=16 len=4096", 16, 4096, 4096)
}
