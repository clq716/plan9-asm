//go:build arm64 || plan9_record

package crc64nvme

import (
	"encoding/binary"
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(crc uint64, p []byte) (checksum uint64)

// portOther lists existing arm64 implementations for the benchmarks.
var portOther = map[string]portFn{}

const portPoly = 0x9a6c9329ac4bc9b5 // CRC-64/NVMe, reflected

// refUpdate computes the CRC bit by bit.
func refUpdate(crc uint64, p []byte) uint64 {
	c := ^crc
	for _, b := range p {
		c ^= uint64(b)
		for i := 0; i < 8; i++ {
			c = c>>1 ^ portPoly&-(c&1)
		}
	}
	return ^c
}

var portTables = func() (t [8][256]uint64) {
	for i := range t[0] {
		c := uint64(i)
		for k := 0; k < 8; k++ {
			c = c>>1 ^ portPoly&-(c&1)
		}
		t[0][i] = c
	}
	for i := range t[0] {
		for k := 1; k < 8; k++ {
			t[k][i] = t[k-1][i]>>8 ^ t[0][byte(t[k-1][i])]
		}
	}
	return
}()

// refFast is the usual table method with 8 bytes per step, as in hash/crc64.
func refFast(crc uint64, p []byte) uint64 {
	t := &portTables
	c := ^crc
	for ; len(p) >= 8; p = p[8:] {
		c ^= binary.LittleEndian.Uint64(p)
		c = t[7][c&0xff] ^ t[6][c>>8&0xff] ^ t[5][c>>16&0xff] ^ t[4][c>>24&0xff] ^
			t[3][c>>32&0xff] ^ t[2][c>>40&0xff] ^ t[1][c>>48&0xff] ^ t[0][c>>56]
	}
	for _, b := range p {
		c = t[0][byte(c)^b] ^ c>>8
	}
	return ^c
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		// Whole blocks, and lengths with a rest that has to be ignored.
		lens := []int{0, 1, 64, 127, 129, 200, 255, 383, 1000}
		for n := 128; n <= 1280; n += 128 {
			lens = append(lens, n)
		}
		for _, n := range append(lens, 4096) {
			for k := 0; k < 10; k++ {
				p := golden.Place[byte](k, n)
				if k >= 6 {
					p = golden.Off[byte](2*k-11, n) // not aligned
				}
				crc := rng.Uint64()
				switch k {
				case 0: // only the start value
					clear(p)
				case 1: // a single bit
					clear(p)
					if n > 0 {
						p[rng.IntN(n)] = 1 << rng.IntN(8)
					}
					crc = ^uint64(0)
				case 2:
					for i := range p {
						p[i] = 0xff
					}
					crc = 0
				default:
					golden.Fill(rng, p)
				}
				want := refFast(crc, p[:n&^127])
				if n <= 512 {
					if slow := refUpdate(crc, p[:n&^127]); slow != want {
						t.Fatalf("references disagree at n=%d", n)
					}
				}
				c := rec.Case(im.Name, fmt.Sprint("n", n), crc, p)
				got := im.Fn(crc, p)
				if got != want {
					t.Fatalf("%s n=%d k=%d: %#x, want %#x", im.Name, n, k, got, want)
				}
				c.Out(got)
			}
		}
	})
}

// TestKnown uses vectors of the NVMe base specification: 4 KiB of 00, of ff, and
// of 00 01 02 ...
func TestKnown(t *testing.T) {
	for _, v := range []struct {
		fill func(i int) byte
		want uint64
	}{
		{func(i int) byte { return 0 }, 0x6482d367eb22b64e},
		{func(i int) byte { return 0xff }, 0xc0ddba7302eca3ac},
		{func(i int) byte { return byte(i) }, 0x3e729f5f6750449c},
	} {
		p := make([]byte, 4096)
		for i := range p {
			p[i] = v.fill(i)
		}
		if got := refUpdate(0, p); got != v.want {
			t.Errorf("reference: %#x, want %#x", got, v.want)
		}
		golden.Each(t, impls, func(im golden.Impl[portFn]) {
			if got := im.Fn(0, p); got != v.want {
				t.Errorf("%s: %#x, want %#x", im.Name, got, v.want)
			}
		})
	}
}

var portSink uint64

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{128, 256, 1024, 4096, 65536} {
		p := make([]byte, n)
		golden.Fill(golden.NewRand(2), p)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				portSink += fn(0, p)
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				portSink += refFast(0, p)
			}
		})
		for who, fn := range portOther {
			golden.Ref(b, who, label, n, func(N int) {
				for i := 0; i < N; i++ {
					portSink += fn(0, p)
				}
			})
		}
	}
}
