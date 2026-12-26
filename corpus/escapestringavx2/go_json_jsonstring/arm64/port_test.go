//go:build arm64 || plan9_record

package jsonstring

import (
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(dst, src unsafe.Pointer, n int, tables *nibbleTables, seqs *[256]uint64) (consumed, written int)

// newNibbleTables returns the tables for the bytes in need, or false if they need
// more than eight distinct sets of low nibbles.
func newNibbleTables(need *[256]bool) (t nibbleTables, ok bool) {
	bits, next := map[uint16]byte{}, 1
	for hi := 0; hi < 16; hi++ {
		var set uint16
		for lo := 0; lo < 16; lo++ {
			if need[hi<<4|lo] {
				set |= 1 << lo
			}
		}
		if set != 0 && bits[set] == 0 {
			bits[set] = byte(next)
			for lo := 0; lo < 16; lo++ {
				if set>>lo&1 != 0 {
					t.Lo[lo] |= byte(next)
				}
			}
			next <<= 1
		}
		t.Hi[hi] = bits[set]
	}
	return t, next <= 256
}

func portSeq(text string) (seq uint64) {
	for i := range text {
		seq |= uint64(text[i]) << (8 * i)
	}
	return seq | uint64(len(text))<<56
}

type portConfig struct {
	need   [256]bool
	tables nibbleTables
	seqs   [256]uint64
	hits   []byte // the bytes with a sequence
}

// newConfig returns the tables of the JSON encoder, with or without the
// characters of HTML.
func newConfig(html bool) *portConfig {
	c := new(portConfig)
	for b := range 0x80 {
		short := strings.IndexByte("\"\\\b\f\n\r\t", byte(b))
		switch {
		case short >= 0:
			c.seqs[b] = portSeq("\\" + "\"\\bfnrt"[short:short+1])
		case b < 0x20 || html && strings.IndexByte("<>&", byte(b)) >= 0:
			c.seqs[b] = portSeq(fmt.Sprintf("\\u%04x", b))
		default:
			continue
		}
		c.need[b] = true
		c.hits = append(c.hits, byte(b))
	}
	c.tables, _ = newNibbleTables(&c.need)
	return c
}

// refReplace follows the contract byte by byte up to the given position.
func refReplace(src []byte, stop int, cfg *portConfig) (dst []byte, consumed int) {
	for i, c := range src[:stop] {
		if !cfg.need[c] {
			dst = append(dst, c)
			continue
		}
		seq := cfg.seqs[c]
		if seq == 0 {
			return dst, i
		}
		for k := uint64(0); k < seq>>56; k++ {
			dst = append(dst, byte(seq>>(8*k)))
		}
		if i+1+32 > len(src) {
			return dst, i + 1
		}
	}
	return dst, stop
}

func portCheck(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, k int, src []byte, cfg *portConfig) (consumed, stop int) {
	t.Helper()
	stop = len(src) &^ 31
	want, wantN := refReplace(src, stop, cfg)
	dst := golden.Place[byte](k, 6*len(src)+32)
	c := rec.Case(im.Name, group, src, &cfg.tables)
	consumed, written := im.Fn(unsafe.Pointer(&dst[0]), unsafe.Pointer(unsafe.SliceData(src)), len(src), &cfg.tables, &cfg.seqs)
	if consumed != wantN || written != len(want) {
		t.Fatalf("%s %s: got %d, %d want %d, %d for %x", im.Name, group, consumed, written, wantN, len(want), src)
	}
	if d := golden.Diff(dst[:written], want); d != "" {
		t.Fatalf("%s %s: %s for %x", im.Name, group, d, src)
	}
	c.Out(dst[:written], consumed, written)
	return consumed, stop
}

// portFill writes bytes that need no replacement, and one that does after every
// gap of 0 to max bytes.
func portFill(src []byte, gap int, cfg *portConfig, rng *rand.Rand) {
	next := len(src)
	if gap >= 0 {
		next = rng.IntN(gap + 1)
	}
	for i := range src {
		for src[i] = byte(rng.Uint32()); cfg.need[src[i]]; {
			src[i] = byte(rng.Uint32())
		}
		if i == next && len(cfg.hits) > 0 {
			src[i] = cfg.hits[rng.IntN(len(cfg.hits))]
			next += 1 + rng.IntN(gap+1)
		}
	}
}

// TestPort uses the tables of the encoder on texts with few and many replacements.
func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		configs := []*portConfig{newConfig(true), newConfig(false)}
		for _, n := range golden.Lens(200, 255, 256, 257, 300, 1000) {
			for k, gap := range []int{-1, 0, 3, 20, 70, 200} {
				src := golden.Place[byte](k, n)
				portFill(src, gap, configs[k%2], rng)
				portCheck(t, rec, im, fmt.Sprint("n", n), k/2, src, configs[k%2])
			}
		}
	})
}

// TestPortPairs places two replacements at all distances, also across blocks.
func TestPortPairs(t *testing.T) {
	rec := golden.Open(t, "pairs")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(2)
		cfg := newConfig(true)
		for _, n := range []int{96, 131, 170} {
			for a := 0; a < 70; a++ {
				for b := a; b < 135 && b < n; b += 1 + rng.IntN(5) {
					src := golden.Place[byte](a, n)
					portFill(src, -1, cfg, rng)
					src[a], src[b] = '<', cfg.hits[rng.IntN(len(cfg.hits))]
					portCheck(t, rec, im, fmt.Sprint("a", a), b, src, cfg)
				}
			}
		}
	})
}

// TestPortTables uses random tables, sequences of all lengths and bytes without
// a sequence, at which the function stops.
func TestPortTables(t *testing.T) {
	rec := golden.Open(t, "tables")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(3)
		stopped := 0
		for k := 0; k < 300; k++ {
			cfg := new(portConfig)
			for ok := false; !ok; cfg.tables, ok = newNibbleTables(&cfg.need) {
				var sets [8]uint32
				for i := range sets {
					sets[i] = rng.Uint32() & rng.Uint32() & rng.Uint32()
				}
				for b := range cfg.need {
					cfg.need[b] = sets[b>>4&7]>>(b&15)&1 != 0 && (k%3 != 0 || b < 0x80)
				}
			}
			for b := range cfg.seqs {
				if rng.IntN(8) == 0 { // no sequence
					cfg.seqs[b] = 0
				} else {
					size := 1 + rng.IntN(6)
					cfg.seqs[b] = rng.Uint64()&(1<<(8*size)-1) | uint64(size)<<56
				}
				if cfg.need[b] {
					cfg.hits = append(cfg.hits, byte(b))
				}
			}
			src := golden.Place[byte](k, 32+rng.IntN(300))
			portFill(src, k%50, cfg, rng)
			if consumed, stop := portCheck(t, rec, im, fmt.Sprint("k", k%30), k/2, src, cfg); consumed < stop && consumed+32 <= len(src) {
				stopped++
			}
		}
		if stopped < 50 && !golden.Varied() {
			t.Fatal("too few stops at a byte without a sequence: ", stopped)
		}
	})
}

// portGo is a plain Go version: a table for every byte, runs are copied at once.
func portGo(dst, src []byte, cfg *portConfig) int {
	start, w := 0, 0
	for i := 0; i < len(src); i++ {
		c := src[i]
		if !cfg.need[c] {
			continue
		}
		w += copy(dst[w:], src[start:i])
		seq := cfg.seqs[c]
		binary.LittleEndian.PutUint64(dst[w:], seq)
		w += int(seq >> 56)
		start = i + 1
	}
	return w + copy(dst[w:], src[start:])
}

var portSink int

func BenchmarkPort(b *testing.B) {
	cfg := newConfig(true)
	texts := []struct{ name, text string }{
		{"clean", "The quick brown fox jumps over the lazy dog while everybody watches it from the garden"},
		{"sparse", "The quick brown fox jumps over the lazy dog, he said \"yes\" and left without any other words <br> again and again as always"},
		{"dense", "hello \"world\" <tag> & \x01 \"a\":\"b\", next"},
	}
	for _, text := range texts {
		// many different places in a long text without a period
		rng := golden.NewRand(1)
		words := strings.Fields(text.text)
		var all []byte
		for len(all) < 1<<18 {
			all = append(append(all, words[rng.IntN(len(words))]...), ' ')
		}
		for _, n := range []int{40, 200, 4096} {
			var srcs [][]byte
			for at := 0; at+n+4 < len(all) && len(srcs) < 4096; at += max(n, 60) {
				for all[at]&0xc0 == 0x80 {
					at++
				}
				srcs = append(srcs, all[at:at+n])
			}
			dst := make([]byte, 6*n+32)
			label := fmt.Sprintf("%s/n=%d", text.name, n)
			golden.Bench(b, impls, label, n, func(fn portFn, N int) {
				for i := 0; i < N; i++ {
					src := srcs[i%len(srcs)]
					_, w := fn(unsafe.Pointer(&dst[0]), unsafe.Pointer(&src[0]), n, &cfg.tables, &cfg.seqs)
					portSink += w
				}
			})
			golden.Ref(b, "go", label, n, func(N int) {
				for i := 0; i < N; i++ {
					portSink += portGo(dst, srcs[i%len(srcs)], cfg)
				}
			})
		}
	}
}
