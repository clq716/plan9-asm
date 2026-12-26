//go:build arm64 || plan9_record

package deflate

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"runtime"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(hist *histogram, tokens []token, buf *BitBuf) int

const (
	portGroup     = 8  // tokens are encoded in groups
	portReserve   = 24 // output bytes that must be free before a group
	portMinTokens = 64 // nothing is done for this many tokens or less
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

// token appends one token bit by bit and returns its length.
func (p *portBits) token(h *histogram, t token) int {
	before := p.bits
	c := h.literalCodes[t&1023]
	p.add(c&0xffffff, c>>24)
	d := uint32(t >> 10 & 511)
	if d < 31 {
		c = h.distanceCodes[d]
		p.add(c&0xffff, c>>24)
		p.add(uint32(t>>19), c>>16&255)
	} else { // a second literal
		c = h.literalCodes[d-31]
		p.add(c&0xffffff, c>>24)
	}
	return p.bits - before
}

// refEncode returns the number of tokens and the bits, which start with those
// of the byte at buf.idx. wrong reports that the original fails: a token does not
// fit, or the last four tokens of a group end in the byte they start in and the
// next group follows (only the version with groups of eight, it does not clear
// the upper half of Y11 at short_codes).
func refEncode(h *histogram, tokens []token, buf *BitBuf) (n int, p portBits, wrong bool) {
	p.add(uint32(buf.bits), uint32(buf.bitLen))
	if len(buf.output) <= portReserve || len(tokens) <= portMinTokens {
		return 0, p, false
	}
	short := false
	for {
		if buf.idx+p.bits/8 > len(buf.output)-portReserve {
			return n, p, wrong
		}
		wrong = wrong || short
		half := 0
		for i := 0; i < portGroup; i++ {
			if i == portGroup/2 {
				half = p.bits / 8
			}
			old := portBits{append([]byte(nil), p.out...), p.bits}
			p.token(h, tokens[n])
			if buf.idx+p.bits/8 > len(buf.output) {
				return n, old, true
			}
			n++
		}
		short = portGroup == 8 && p.bits/8 == half
		if n > len(tokens)-2*portGroup {
			return n, p, wrong
		}
	}
}

// portHist makes codes with random bits of lo to hi bits for literals and
// distances; length codes include up to 5 extra bits.
func portHist(rng *rand.Rand, k, lo, hi int) *histogram {
	h := golden.New[histogram](k)
	code := func(lo, hi int) uint32 {
		n := lo + rng.IntN(hi-lo+1)
		return rng.Uint32()&(1<<n-1) | uint32(n)<<24
	}
	for i := range h.literalCodes {
		h.literalCodes[i] = code(lo, hi)
		if i > 256 {
			h.literalCodes[i] = code(lo+rng.IntN(6), hi+5)
		}
	}
	for i := range h.distanceCodes {
		c := code(lo, hi)
		h.distanceCodes[i] = c | uint32(max(0, i/2-1))<<16
	}
	h.distanceCodes[30] = 0
	for i := range 4 {
		h.literalCodes[i] = code(lo, lo)
	}
	return h
}

// barely returns an output size that is or just is not enough to start one of the groups.
func barely(rng *rand.Rand, h *histogram, tokens []token, bitLen int) int {
	groups := rng.IntN(len(tokens) / portGroup)
	if rng.IntN(2) == 0 {
		groups %= 4 // the first groups are special
	}
	for _, tok := range tokens[:portGroup*groups] {
		bitLen += new(portBits).token(h, tok)
	}
	return bitLen/8 + portReserve - 1 + rng.IntN(3)
}

// exactHist is made for exactToken. Only the bits of mask may be set in codes.
func exactHist(rng *rand.Rand, k int, mask uint32) *histogram {
	h := portHist(rng, k, 5, 9)
	code := func(n int) uint32 { return rng.Uint32()&mask&(1<<n-1) | uint32(n)<<24 }
	for n := 0; n <= 15; n++ {
		h.literalCodes[n] = code(n)
	}
	h.literalCodes[257] = code(20)
	for d := 0; d <= 17; d++ {
		n := min(15, 11+d)
		h.distanceCodes[d] = code(n) | uint32(11+d-n)<<16
	}
	return h
}

// exactToken has a length of n bits, 0 to 48. The extra bits are zero if zero is set.
func exactToken(rng *rand.Rand, h *histogram, n int, zero bool) token {
	switch {
	case n <= 15:
		return token(n | 30<<10)
	case n <= 30:
		return token(n - 15 | (31+15)<<10)
	}
	d := n - 31
	if zero {
		return token(257 | d<<10)
	}
	return token(257|d<<10) | token(rng.IntN(1<<(h.distanceCodes[d]>>16&255)))<<19
}

// portToken draws a pair of literals, a single literal or a match.
func portToken(rng *rand.Rand, h *histogram, matches int) token {
	if rng.IntN(100) < matches {
		d := rng.IntN(30)
		return token(257+rng.IntN(256)) | token(d)<<10 | token(rng.IntN(1<<(h.distanceCodes[d]>>16&255)))<<19
	}
	t := token(rng.IntN(257))
	if rng.IntN(4) == 0 {
		return t | 30<<10
	}
	return t | token(31+rng.IntN(256))<<10
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		run := func(group string, k int, h *histogram, tokens []token, idx, bitLen, size int) {
			// The original stores up to 15 bytes behind the output.
			slack := 0
			if runtime.GOARCH == "amd64" {
				slack = 16
			}
			out := golden.Place[byte](k, size+slack)[:size:size]
			buf := golden.New[BitBuf](k + 1)
			*buf = BitBuf{output: out, idx: idx, bits: rng.Uint64() & (1<<bitLen - 1), bitLen: bitLen}
			before := append([]byte(nil), out[:min(idx, size)]...)
			n, bits, wrong := refEncode(h, tokens, buf)
			var c *golden.Case
			if wrong {
				if slack > 0 {
					return
				}
			} else {
				c = rec.Case(im.Name, group, h, tokens, size, idx, buf.bits, bitLen)
			}
			old := *buf
			got := im.Fn(h, tokens, buf)
			if got != n {
				t.Fatalf("%s %s: %d tokens, want %d of %d", im.Name, group, got, n, len(tokens))
			}
			if &buf.output[0] != &old.output[0] || len(buf.output) != size || cap(buf.output) != size {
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
			if !bytes.Equal(before, out[:len(before)]) {
				t.Fatalf("%s %s: bytes in front of idx changed", im.Name, group)
			}
			if c != nil {
				c.Out(got, out[:buf.idx], buf.idx, buf.bits, buf.bitLen)
			}
		}
		for i := 0; i < 400; i++ {
			// Lengths around the limits of 28 to 32 bits per token and 56 per pair occur as well.
			// Codes without bits are treated like the others.
			r := [][2]int{{4, 9}, {1, 1}, {1, 15}, {11, 15}, {6, 8}, {1, 3}, {0, 15}}[rng.IntN(7)]
			h := portHist(rng, i, r[0], r[1])
			n := portMinTokens - 3 + rng.IntN(5*portGroup+4)
			tokens := golden.Place[token](i, n)
			for j := range tokens {
				tokens[j] = portToken(rng, h, []int{30, 0, 10, 100, 1}[i%5])
			}
			if i%4 < 2 { // the last group is short
				end := portGroup * ((n-2*portGroup)/portGroup + 1)
				for j := max(0, end-portGroup+i/4%3); j < end; j++ {
					tokens[j] = token(rng.IntN(4) | 30<<10)
				}
			}
			idx, bitLen := rng.IntN(3)*rng.IntN(40), rng.IntN(8)
			total := 0
			for _, tok := range tokens {
				total += new(portBits).token(h, tok)
			}
			if i%2 == 0 {
				run("long", i, h, tokens, idx, bitLen, idx+total/8+200)
				continue
			}
			// The output ends anywhere, or near the end of the last group.
			size := idx + rng.IntN(total/8+80)
			switch i / 2 % 4 {
			case 0:
				size = idx + max(0, total/8-rng.IntN(100))
			case 1, 2: // barely enough or not enough for one more group
				size = idx + barely(rng, h, tokens, bitLen)
			}
			if size > 0 {
				run("full", i, h, tokens, min(idx, size), bitLen, size)
			}
		}
		// Single tokens over 32 bits and single pairs over 56 bits among short ones.
		for i := 0; i < 300; i++ {
			// Some cases have codes with small values, only even lengths, or hardly any other bits.
			mask := []uint32{^uint32(0), 1, ^uint32(0), ^uint32(0)}[i%4]
			even, tiny := rng.IntN(3) == 0, rng.IntN(2) == 0
			h := exactHist(rng, i, mask)
			tokens := golden.Place[token](i, portMinTokens+1+rng.IntN(5*portGroup))
			total := 0
			exact := func(n int) token {
				if even {
					n += n & 1
				}
				return exactToken(rng, h, n, mask == 1)
			}
			for j := range tokens {
				tokens[j] = exact(3 + rng.IntN(10))
				if tiny {
					tokens[j] = exact(rng.IntN(3))
				}
			}
			for j := rng.IntN(2 * portGroup); j+1 < len(tokens); j += 2 * portGroup {
				a := 33 + rng.IntN(16)
				b := 1 + rng.IntN(56-a)
				switch {
				case i%3 == 1:
					a = 25 + rng.IntN(8)
					b = 57 - a + rng.IntN(32-(57-a)+1)
				case i%12 == 0:
					a, b = 32, 24
				}
				j0 := j &^ 1
				tokens[j0+j%2], tokens[j0+1-j%2] = exact(a), exact(b)
			}
			if i%5 == 0 { // long ones only
				for j := range tokens {
					tokens[j] = exact(20 + rng.IntN(1+i%4*9))
				}
			}
			for _, tok := range tokens {
				total += new(portBits).token(h, tok)
			}
			size := total/8 + 200
			bitLen := rng.IntN(8)
			if i%10 < 6 {
				size = barely(rng, h, tokens, bitLen)
			}
			run("exact", i, h, tokens, 0, bitLen, size)
		}
	})
}

// portAbove grows the stack until it lies above the address p and calls f.
func portAbove(p uintptr, depth int, f func()) {
	var pad [1024]byte
	if depth == 0 || uintptr(unsafe.Pointer(&pad)) > p {
		f()
	} else {
		portAbove(p, depth-1, f)
	}
	runtime.KeepAlive(&pad)
}

// TestPortStale encodes twice without Case in between, so that the second call
// finds the lengths and limits of the first one in the registers. The second output
// is the beginning of the first one and usually too small.
func TestPortStale(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(2)
		short, long := *portHist(rng, 0, 1, 2), *portHist(rng, 1, 13, 15)
		exact, small := *exactHist(rng, 0, ^uint32(0)), *exactHist(rng, 1, 1)
		low := make([]byte, 1200)
		// Outputs on both sides of the stack: a leftover stack address must not pass for the limit.
		portAbove(uintptr(unsafe.Pointer(&low[0])), 2000, func() {
			var bufs [2]BitBuf
			for i := 0; i < 150; i++ {
				h := [][2]*histogram{{&short, &long}, {&short, &exact}, {&long, &short}, {&exact, &exact}, {&small, &long}}[i%5]
				out := golden.Place[byte](i, 1200)
				if rng.IntN(3) == 0 {
					out = low
				}
				var tokens [2][]token
				for j := range bufs {
					tokens[j] = golden.Place[token](j, portMinTokens+1+rng.IntN(5*portGroup))
					for k := range tokens[j] {
						if h[j] == &small {
							tokens[j][k] = exactToken(rng, &small, 1+rng.IntN(3), true)
						} else if h[j] == &exact { // the first pairs of the second call have more than 56 bits
							tokens[j][k] = exactToken(rng, &exact, 4+j*(27-k/2%8), false)
						} else {
							tokens[j][k] = portToken(rng, h[j], 20)
						}
					}
					bufs[j] = BitBuf{output: out}
				}
				size := 1200
				if rng.IntN(2) == 0 {
					size = barely(rng, h[1], tokens[1], 0)
				}
				bufs[1].output = out[:size:size]
				n, bits, wrong := refEncode(h[1], tokens[1], &bufs[1])
				if wrong && runtime.GOARCH == "amd64" {
					continue
				}
				im.Fn(h[0], tokens[0], &bufs[0])
				behind := append([]byte(nil), out[size:]...)
				got := im.Fn(h[1], tokens[1], &bufs[1])
				buf := &bufs[1]
				if got != n || buf.idx != bits.bits/8 || buf.bitLen != bits.bits%8 {
					t.Fatalf("%s %d: %d tokens, stopped at %d+%d bits, want %d, %d bits", im.Name, i, got, buf.idx, buf.bitLen, n, bits.bits)
				}
				if d := golden.Diff(out[:buf.idx], bits.out[:buf.idx]); d != "" {
					t.Fatalf("%s %d: output %s", im.Name, i, d)
				}
				if runtime.GOARCH == "arm64" && !bytes.Equal(behind, out[size:]) {
					t.Fatalf("%s %d: bytes behind the output changed", im.Name, i)
				}
			}
		})
	})
}

// goEncode is the portable loop: one token at a time, eight bytes per store.
func goEncode(h *histogram, tokens []token, buf *BitBuf) int {
	codes := (*[31 + 513]uint32)(unsafe.Pointer(h))
	out, idx, bits, used := buf.output, buf.idx, buf.bits, uint(buf.bitLen)
	n := 0
	for _, t := range tokens {
		if idx > len(out)-8 {
			break
		}
		lit := codes[31+(t&1023)]
		dist := codes[t>>10&511]
		code := uint64(dist&0xffff|uint32(t>>19)<<(dist>>24&31))<<(lit>>24&63) | uint64(lit&0xffffff)
		bits |= code << (used & 63)
		used += uint(lit>>24 + dist>>24 + dist>>16&255)
		binary.LittleEndian.PutUint64(out[idx:], bits)
		idx += int(used >> 3)
		bits >>= used & 56
		used &= 7
		n++
	}
	buf.idx, buf.bits, buf.bitLen = idx, bits, int(used)
	return n
}

func BenchmarkPort(b *testing.B) {
	for _, kind := range []string{"literals", "mixed", "matches", "long"} {
		for _, n := range []int{128, 4096} {
			rng := golden.NewRand(2)
			h := portHist(rng, 0, 4, 9)
			if kind == "long" {
				h = portHist(rng, 0, 9, 15)
			}
			tokens := make([]token, n)
			for i := range tokens {
				tokens[i] = portToken(rng, h, map[string]int{"literals": 0, "mixed": 30, "matches": 100, "long": 50}[kind])
			}
			buf := &BitBuf{output: make([]byte, 8*n+64)}
			label := fmt.Sprint(kind, n)
			golden.Bench(b, impls, label, 4*n, func(fn portFn, N int) {
				for i := 0; i < N; i++ {
					buf.idx, buf.bits, buf.bitLen = 0, 0, 0
					fn(h, tokens, buf)
				}
			})
			golden.Ref(b, "go", label, 4*n, func(N int) {
				for i := 0; i < N; i++ {
					buf.idx, buf.bits, buf.bitLen = 0, 0, 0
					goEncode(h, tokens[:n-2*portGroup+portGroup], buf)
				}
			})
		}
	}
}
