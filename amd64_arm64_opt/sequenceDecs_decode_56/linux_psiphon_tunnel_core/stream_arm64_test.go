// Origin: the bit reader of the plain Go code from klauspost/compress, zstd/seqdec_generic.go (BSD-3-Clause).

// Copyright 2019+ Klaus Post. All rights reserved.
// Use of this source code is governed by a BSD-style license; see the LICENSE
// file of github.com/klauspost/compress.

package zstd

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"io"
	"math/bits"
	"math/rand/v2"
	"os"
	"testing"

	"plan9asm/amd64_arm64_opt/internal/check"
)

// refBits reads the backward bit stream like seqdec_generic.go of klauspost/compress/zstd.
type refBits struct {
	value    uint64
	cursor   int
	bitsRead uint8
}

func (s refBits) get(n uint8) (refBits, int) {
	if n == 0 {
		return s, 0
	}
	v := uint32((s.value << (s.bitsRead & 63)) >> ((64 - n) & 63))
	s.bitsRead += n
	return s, int(v)
}

func (s refBits) fill(in []byte) refBits {
	if s.bitsRead < 32 {
		return s
	}
	if s.cursor >= 4 {
		s.cursor -= 4
		s.value = (s.value << 32) | uint64(binary.LittleEndian.Uint32(in[s.cursor:]))
		s.bitsRead -= 32
		return s
	}
	s.bitsRead -= uint8(8 * s.cursor)
	for s.cursor > 0 {
		s.cursor--
		s.value = (s.value << 8) | uint64(in[s.cursor])
	}
	return s
}

// refCode is one length or offset code: value = base + extra bits.
type refCode struct {
	base uint32
	bits uint8
}

// refCodes returns the literal length, match length and offset codes of RFC 8878.
func refCodes() (ll, ml, of []refCode) {
	grow := func(c []refCode, base uint32, bits ...uint8) []refCode {
		for _, b := range bits {
			c = append(c, refCode{base, b})
			base += 1 << b
		}
		return c
	}
	ll = grow(nil, 0, make([]uint8, 16)...)
	ll = grow(ll, 16, 1, 1, 1, 1, 2, 2, 3, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
	ml = grow(nil, 3, make([]uint8, 32)...)
	ml = grow(ml, 35, 1, 1, 1, 1, 2, 2, 3, 3, 4, 4, 5, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
	of = []refCode{{0, 0}, {1, 1}}
	for b := uint8(2); b <= 30; b++ {
		of = append(of, refCode{1<<b - 3, b})
	}
	return
}

// refTable builds the FSE decoding table for the codes of all 1<<log states.
func refTable(dst []decSymbol, log int, pick func(i int) refCode) {
	count, codes := map[refCode]int{}, make([]refCode, 1<<log)
	for i := range codes {
		codes[i] = pick(i)
		count[codes[i]]++
	}
	for i, c := range codes {
		x := count[c]
		count[c]++
		nb := log - (bits.Len(uint(x)) - 1)
		next := x<<nb - 1<<log
		dst[i] = decSymbol(c.base)<<32 | decSymbol(next)<<16 | decSymbol(c.bits)<<8 | decSymbol(nb)
	}
}

type tables struct{ ll, ml, of []decSymbol }

// histograms of the codes in blocks of typical files
var usage = map[string][3][]int{
	"source": {
		{8516, 1288, 631, 430, 308, 167, 97, 70, 44, 30, 23, 12, 7, 3, 5, 2, 7, 2, 3, 1},
		{0, 40, 1902, 1244, 696, 1951, 1290, 963, 690, 562, 385, 289, 221, 208, 168, 136, 107, 79, 89, 89, 56, 44, 38, 29, 33, 45, 16, 26, 18, 21, 9, 10, 27, 16, 16, 13, 13, 14, 19, 24, 20, 8, 13, 9},
		{270, 0, 20, 18, 143, 397, 535, 612, 578, 635, 678, 751, 857, 959, 974, 892, 971, 1119, 725, 512}},
	"binary": {
		{2966, 2154, 1400, 782, 466, 347, 298, 341, 224, 153, 123, 105, 78, 74, 72, 48, 95, 66, 50, 38, 67, 20, 43, 13, 8, 4},
		{0, 562, 2512, 1298, 679, 1461, 824, 589, 348, 274, 217, 147, 100, 121, 116, 57, 52, 42, 38, 57, 44, 40, 25, 31, 28, 26, 26, 11, 13, 25, 30, 14, 31, 31, 18, 13, 24, 13, 29, 18, 18, 6, 17, 9, 0, 1},
		{2429, 0, 20, 51, 105, 203, 312, 329, 326, 409, 430, 484, 532, 607, 696, 871, 898, 650, 456, 190}},
	"json": {
		{1909, 183, 33, 30, 21, 7, 14, 7, 7, 6, 6, 4, 7, 12, 43, 7, 12, 7, 6, 5, 13, 9, 11, 6, 35, 5},
		{0, 15, 116, 52, 37, 99, 98, 125, 125, 70, 95, 85, 48, 39, 47, 16, 18, 29, 43, 47, 49, 31, 35, 60, 41, 51, 40, 27, 40, 27, 19, 59, 49, 49, 21, 28, 49, 56, 50, 39, 22, 88, 74, 105, 43, 49},
		{372, 0, 2, 4, 17, 141, 32, 47, 169, 159, 457, 170, 116, 105, 88, 83, 102, 131, 148, 62}},
	"xml": {
		{386, 1145, 677, 167, 160, 14, 13, 8, 6, 1, 1, 0, 1},
		{1, 35, 11, 2, 3, 4, 0, 0, 0, 4, 15, 43, 51, 115, 61, 135, 80, 64, 90, 47, 47, 55, 51, 255, 94, 9, 2, 6, 8, 113, 2, 24, 6, 8, 21, 124, 12, 205, 102, 61, 244, 98, 167, 79, 24, 1},
		{1198, 104, 0, 0, 0, 0, 0, 0, 1, 18, 15, 25, 45, 62, 132, 139, 284, 406, 146, 4}},
}

// usedTables returns the tables that an encoder makes for one of these histograms.
func usedTables(name string) tables {
	ll, ml, of := refCodes()
	table := func(codes []refCode, used []int, log int) []decSymbol {
		total, size := 0, 1<<log
		for _, u := range used {
			total += u
		}
		norm, most, left := make([]int, len(used)), 0, size
		for i, u := range used {
			if u > 0 {
				norm[i] = max(u*size/total, 1)
			}
			left -= norm[i]
			if norm[i] > norm[most] {
				most = i
			}
		}
		norm[most] += left
		cells, pos := make([]refCode, size), 0
		for i, n := range norm {
			for ; n > 0; n-- {
				cells[pos] = codes[i]
				pos = (pos + size>>1 + size>>3 + 3) & (size - 1)
			}
		}
		dst := make([]decSymbol, maxTablesize)
		refTable(dst, log, func(i int) refCode { return cells[i] })
		return dst
	}
	u := usage[name]
	return tables{table(ll, u[0], 8), table(ml, u[1], 9), table(of, u[2], 8)}
}

// newReader returns a reader with left unread bits; extra bytes of the window
// have been consumed but not refilled, as after bitReader.fill.
func newReader(in []byte, left, extra int) *bitReader {
	b := check.New[bitReader](extra)
	*b = bitReader{in: in}
	if len(in) >= 8 {
		b.cursor = min(max((left+7)/8-8, 0)+extra, len(in)-8)
		b.value = binary.LittleEndian.Uint64(in[b.cursor:])
	} else {
		for i := len(in) - 1; i >= 0; i-- {
			b.value = b.value<<8 | uint64(in[i])
		}
	}
	b.bitsRead = uint8(8*b.cursor + 64 - left)
	return b
}

// dropLow removes the lowest n bits of the little endian integer in.
func dropLow(in []byte, n int) []byte {
	out := make([]byte, len(in)-n/8)
	for i := range out {
		v := uint(in[i+n/8])
		if i+n/8+1 < len(in) {
			v |= uint(in[i+n/8+1]) << 8
		}
		out[i] = byte(v >> (n % 8))
	}
	return out
}

// realBlock is a block from zstd/testdata/seqs.zip of klauspost/compress: the
// tables, the rest of the bit stream and the initial states.
type realBlock struct {
	tab        tables
	ll, ml, of uint64
	in         []byte
	left       int
}

func readBlock(tb testing.TB, name string, ll, ml, of uint64, left int) realBlock {
	z, err := os.ReadFile("testdata/" + name)
	if err != nil {
		tb.Fatal(err)
	}
	raw, err := io.ReadAll(flate.NewReader(bytes.NewReader(z)))
	if err != nil {
		tb.Fatal(err)
	}
	tab := make([]decSymbol, 3*maxTablesize)
	for i := range tab {
		tab[i] = decSymbol(binary.LittleEndian.Uint64(raw[8*i:]))
	}
	return realBlock{tables{tab[:maxTablesize], tab[maxTablesize : 2*maxTablesize], tab[2*maxTablesize:]}, ll, ml, of, raw[8*len(tab):], left}
}

func randomStream(rng *rand.Rand, n int) []byte {
	in := make([]byte, n)
	check.Fill(rng, in)
	return in
}
