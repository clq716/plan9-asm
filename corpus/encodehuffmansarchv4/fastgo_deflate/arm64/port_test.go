//go:build arm64 || plan9_record

// Origin: goEncode from intel/fastgo, compress/flate/internal/deflate/huffmanonly_other.go (BSD-3-Clause).

package deflate

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(hist *histogram, input []byte, buf *BitBuf) int

const (
	portGroup   = 16 // bytes are encoded in groups
	portReserve = 56 // output bytes that must be free before a group
)

// portBits collects single bits.
type portBits struct {
	out  []byte
	bits int
}

func (p *portBits) add(v uint32, n uint32) {
	for ; n > 0; n-- {
		if p.bits%8 == 0 {
			p.out = append(p.out, 0)
		}
		p.out[p.bits/8] |= byte(v&1) << (p.bits % 8)
		p.bits++
		v >>= 1
	}
}

// refEncode returns the number of input bytes used and the bits, which start
// with those of the byte at buf.idx.
func refEncode(h *histogram, input []byte, buf *BitBuf) (n int, p portBits) {
	p.add(uint32(buf.bits), uint32(buf.bitLen))
	if len(buf.output) <= portReserve || len(input) <= 2*portGroup {
		return 0, p
	}
	for n <= len(input)-2*portGroup && buf.idx+p.bits/8 <= len(buf.output)-portReserve {
		for _, b := range input[n : n+portGroup] {
			c := h.literalCodes[b]
			p.add(c&0xffffff, c>>24)
		}
		n += portGroup
	}
	return n, p
}

// portHist makes codes with random bits of lo to hi bits.
func portHist(rng *rand.Rand, k, lo, hi int) *histogram {
	h := golden.New[histogram](k)
	for i := range h.literalCodes {
		n := lo + rng.IntN(hi-lo+1)
		h.literalCodes[i] = rng.Uint32()&(1<<n-1) | uint32(n)<<24
	}
	for i := range h.distanceCodes {
		h.distanceCodes[i] = rng.Uint32()
	}
	return h
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		run := func(group string, k int, h *histogram, input []byte, idx, bitLen, size int) {
			out := golden.Place[byte](k, size)
			buf := golden.New[BitBuf](k + 1)
			*buf = BitBuf{output: out, idx: idx, bits: rng.Uint64() & (1<<bitLen - 1), bitLen: bitLen}
			before := append([]byte(nil), out[:idx]...)
			n, bits := refEncode(h, input, buf)
			old := *buf
			c := rec.Case(im.Name, group, h, input, size, idx, buf.bits, bitLen)
			got := im.Fn(h, input, buf)
			if got != n {
				t.Fatalf("%s %s: %d bytes, want %d of %d", im.Name, group, got, n, len(input))
			}
			if &buf.output[0] != &old.output[0] || len(buf.output) != size || cap(buf.output) != cap(out) {
				t.Fatalf("%s %s: output changed", im.Name, group)
			}
			if buf.idx != idx+bits.bits/8 || buf.bitLen != bits.bits%8 {
				t.Fatalf("%s %s: stopped at %d+%d bits, want %d+%d", im.Name, group, buf.idx, buf.bitLen, idx+bits.bits/8, bits.bits%8)
			}
			if d := golden.Diff(out[idx:buf.idx], bits.out[:bits.bits/8]); d != "" {
				t.Fatalf("%s %s: output %s", im.Name, group, d)
			}
			last := uint64(0)
			if bits.bits%8 != 0 {
				last = uint64(bits.out[bits.bits/8])
			}
			if buf.bits != last {
				t.Fatalf("%s %s: bits %#x want %#x", im.Name, group, buf.bits, last)
			}
			if !bytes.Equal(before, out[:idx]) {
				t.Fatalf("%s %s: bytes in front of idx changed", im.Name, group)
			}
			c.Out(got, out[:buf.idx], buf.idx, buf.bits, buf.bitLen)
		}
		for i := 0; i < 500; i++ {
			// Codes without bits are treated like the others.
			r := [][2]int{{4, 12}, {1, 1}, {1, 15}, {12, 15}, {1, 2}, {15, 24}, {24, 24}, {0, 24}}[rng.IntN(8)]
			h := portHist(rng, i, r[0], r[1])
			first := byte(i / 2 % 2 * 2)
			if i%2 == 0 { // for groups of four with exactly 56, 57, 64 or 65 bits
				h.literalCodes[0] = 14<<24 | 0x3fff
				h.literalCodes[1] = 15<<24 | 0x7fff
				h.literalCodes[2] = 16<<24 | 0xffff
				h.literalCodes[3] = 17<<24 | 0x1ffff
			}
			input := golden.Place[byte](i, 28+i%115)
			golden.Fill(rng, input)
			if i%2 == 0 {
				for j := i % (portGroup + 4); j < len(input); j += portGroup + 4 {
					at := j &^ 3
					for k := at; k < min(at+4, len(input)); k++ {
						input[k] = first
					}
					if i/4%2 == 0 {
						input[j] = first + 1
					}
				}
			}
			idx, bitLen := rng.IntN(3)*rng.IntN(40), rng.IntN(8)
			size := idx + 3*len(input) + 100
			switch i % 3 {
			case 1:
				size = idx + rng.IntN(60+len(input))
			case 2: // barely enough or not enough for one more group
				at := bitLen
				for _, b := range input[:portGroup*rng.IntN(len(input)/portGroup)] {
					at += int(h.literalCodes[b] >> 24)
				}
				size = idx + at/8 + portReserve - 1 + rng.IntN(3)
			}
			if size > 0 {
				run(fmt.Sprint("max", r[1]), i, h, input, idx, bitLen, size)
			}
		}
	})
}

// TestPortStale encodes twice without Case in between, so that the second call
// finds the lengths of the first one in the registers.
func TestPortStale(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(2)
		short, long, mixed := *portHist(rng, 0, 1, 2), *portHist(rng, 1, 15, 24), *portHist(rng, 2, 0, 24)
		for i := 0; i < 90; i++ {
			h := [][2]*histogram{{&short, &long}, {&short, &mixed}, {&long, &short}}[i%3]
			var bufs [2]BitBuf
			var inputs [2][]byte
			for j := range bufs {
				inputs[j] = golden.Place[byte](j, 33+rng.IntN(60))
				golden.Fill(rng, inputs[j])
				bufs[j] = BitBuf{output: golden.Place[byte](j, 400)}
			}
			n, bits := refEncode(h[1], inputs[1], &bufs[1])
			im.Fn(h[0], inputs[0], &bufs[0])
			got := im.Fn(h[1], inputs[1], &bufs[1])
			buf := &bufs[1]
			if got != n || buf.idx != bits.bits/8 || buf.bitLen != bits.bits%8 {
				t.Fatalf("%s %d: %d bytes, stopped at %d+%d bits, want %d, %d bits", im.Name, i, got, buf.idx, buf.bitLen, n, bits.bits)
			}
			if d := golden.Diff(buf.output[:buf.idx], bits.out[:buf.idx]); d != "" {
				t.Fatalf("%s %d: output %s", im.Name, i, d)
			}
		}
	})
}

// goEncode has the main loop of the portable encoder of intel/fastgo: three
// literals per store.
//
// Copyright (c) 2024, Intel Corporation.
// SPDX-License-Identifier: BSD-3-Clause
func goEncode(h *histogram, data []byte, buf *BitBuf) (num int) {
	output, idx, bits, bitLen := buf.output, buf.idx, buf.bits, uint(buf.bitLen)
	codes := (*[256]uint32)(h.literalCodes[:])
	for num < len(data)-3 {
		in := data[num : num+3 : num+3]
		num += 3
		c := codes[in[0]]
		bits |= uint64(c&0xffffff) << (bitLen & 63)
		bitLen += uint(c >> 24)
		c = codes[in[1]]
		bits |= uint64(c&0xffffff) << (bitLen & 63)
		bitLen += uint(c >> 24)
		c = codes[in[2]]
		bits |= uint64(c&0xffffff) << (bitLen & 63)
		bitLen += uint(c >> 24)
		if idx > len(output)-8 {
			break
		}
		binary.LittleEndian.PutUint64(output[idx:], bits)
		idx += int(bitLen >> 3)
		bits >>= bitLen & 56
		bitLen &= 7
	}
	buf.idx, buf.bits, buf.bitLen = idx, bits, int(bitLen)
	return num
}

func BenchmarkPort(b *testing.B) {
	for _, hi := range []int{8, 15} {
		for _, n := range []int{64, 1024, 65536} {
			rng := golden.NewRand(2)
			h := portHist(rng, 0, 5, hi)
			if hi == 15 {
				h = portHist(rng, 0, 13, hi)
			}
			input := make([]byte, n+16) // so that n bytes are encoded
			golden.Fill(rng, input)
			buf := &BitBuf{output: make([]byte, 2*n+100)}
			label := fmt.Sprintf("max%d_%d", hi, n)
			golden.Bench(b, impls, label, n, func(fn portFn, N int) {
				for i := 0; i < N; i++ {
					buf.idx, buf.bits, buf.bitLen = 0, 0, 0
					fn(h, input, buf)
				}
			})
			golden.Ref(b, "go", label, n, func(N int) {
				for i := 0; i < N; i++ {
					buf.idx, buf.bits, buf.bitLen = 0, 0, 0
					goEncode(h, input[:n+2], buf)
				}
			})
		}
	}
}
