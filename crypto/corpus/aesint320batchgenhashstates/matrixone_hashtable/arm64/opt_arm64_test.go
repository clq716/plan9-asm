package hashtable

import (
	"encoding/binary"
	"fmt"
	"math/bits"
	"testing"

	upstream "plan9asm/crypto/corpus/aesint320batchgenhashstates/matrixone_hashtable/arm64/upstream"
	"plan9asm/crypto/internal/check"
)

const words = 5 // of a row

type optFn = func(data *[words]uint64, states *[3]uint64, length int)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialAesInt320BatchGenHashStates)},
	{Name: "opt", Need: "aes", Fn: aesInt320BatchGenHashStates},
}

type block [2]uint64

func (a block) xor(b block) block { return block{a[0] ^ b[0], a[1] ^ b[1]} }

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
	var in, out [16]byte
	binary.LittleEndian.PutUint64(in[:], x[0])
	binary.LittleEndian.PutUint64(in[8:], x[1])
	for c := 0; c < 4; c++ {
		w := table[in[4*c]] ^ bits.RotateLeft32(table[in[(4*c+5)&15]], 8) ^ bits.RotateLeft32(table[in[(4*c+10)&15]], 16) ^ bits.RotateLeft32(table[in[(4*c+15)&15]], 24)
		binary.LittleEndian.PutUint32(out[4*c:], w)
	}
	return block{binary.LittleEndian.Uint64(out[:]), binary.LittleEndian.Uint64(out[8:])}
}

var pi = [8]block{{0x822233b93c11087c, 0xd2b32f4adde873da}, {0xae9c2fc7dd17bcdb, 0x859110441a1569fc}, {0x47087d794fffb5c9, 0xb7b6c8f565414445}, {0xfd260edabb308f8d, 0x3ddefc67bc565a13},
	{0xe4c1d50223544f10, 0xaf40e05725c3192b}, {0x281d8ab9a16382e9, 0xddc10c903b63a6cf}, {0x852d3ad603e8df72, 0xa6642b57d1011deb}, {0x5063d25a1cb7b6b9, 0xb2623e6241e8e46e}}

func reference(row []uint64) [3]uint64 {
	x, y := block{row[0], row[1]}, block{row[words-2], row[words-1]}
	var a, k, b block
	if words == 5 {
		z := block{row[2], row[3]}
		k = round(z.xor(round(pi[1]))).xor(pi[2])
		a = round(round(x.xor(round(pi[0]))).xor(round(pi[3])).xor(y))
		b = round(round(x.xor(round(pi[4]))).xor(round(pi[5])).xor(z)).xor(round(y.xor(round(pi[6])))).xor(pi[7])
	} else {
		k = round(pi[3]).xor(pi[2])
		a = round(round(y.xor(round(pi[1]))).xor(round(pi[0])).xor(x))
		b = round(round(x.xor(round(pi[4]))).xor(round(pi[5])).xor(y)).xor(round(pi[6])).xor(pi[7])
	}
	for i := 0; i < 2; i++ {
		a, k = round(a.xor(k)), a.xor(k)
	}
	a = a.xor(k)
	return [3]uint64{a[0] ^ a[1], b[0], b[1]}
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for _, n := range check.Lens(26, 31, 32, 33, 64, 65, 255, 256) {
			for k := 0; k < 4 && n > 0; k++ { // length 0 never ends in the official code
				data, states := check.Place[[words]uint64](k, n), check.Place[[3]uint64](k/2, n)
				for i := range data {
					check.Fill(rng, data[i][:])
				}
				if k == 3 && words == 3 { // in place
					states = check.Place[[3]uint64](n, n)
					for i := range states {
						copy(states[i][:], data[i][:])
					}
				}
				want := make([][3]uint64, n)
				for i := range want {
					want[i] = reference(data[i][:])
				}
				c := rec.Case(im.Name, fmt.Sprint("n", n), data)
				if k == 3 && words == 3 {
					im.Fn((*[words]uint64)(states[0][:]), &states[0], n)
				} else {
					im.Fn(&data[0], &states[0], n)
				}
				if d := check.Diff(states, want); d != "" {
					t.Fatalf("%s n=%d k=%d: %s", im.Name, n, k, d)
				}
				c.Out(states)
			}
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	for _, n := range []int{1, 3, 8, 64, 256} { // callers pass up to 256 rows at once
		data, states := make([][words]uint64, n), make([][3]uint64, n)
		check.Bench(b, impls, fmt.Sprint("rows=", n), n*8*words, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(&data[0], &states[0], n)
			}
		})
	}
}
