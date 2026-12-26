//go:build arm64 || plan9_record

package deflate

import (
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"math/bits"
	"math/rand/v2"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(base *level1context, input []byte, processed int, offset int, tokens []token, maxToken int) (nOffset int, ntokens []token)

const portWindow = 1 << 15

var refCastagnoli = crc32.MakeTable(crc32.Castagnoli)

// refSymbol is the distance code of RFC 1951, section 3.2.5.
func refSymbol(dist int) (symbol, extra int) {
	base := 1
	for symbol = 0; symbol < 30; symbol++ {
		size := 1 << max(symbol/2-1, 0)
		if dist < base+size {
			return symbol, dist - base
		}
		base += size
	}
	panic("distance")
}

// refLz77 states the match policy of the original in plain Go. A token holds a
// literal or 254+length in bits 0-9, a distance symbol (30: none, 31+x: a second
// literal x) in bits 10-18 and the extra distance bits above.
func refLz77(ctx *level1context, input []byte, processed, offset int, tokens []token, maxToken int) (int, []token) {
	i, last := offset, len(input)-16
	if i > last {
		return i, tokens
	}
	slot := func(i int) *uint16 {
		h := ^crc32.Update(^uint32(0), refCastagnoli, input[i:i+4])
		return &ctx.table[h%uint32(len(ctx.table))]
	}
	pos := func(i int) uint16 { return uint16(processed - offset + i) }
	probe := func(i int) (dist int) { // the previous position with this hash
		s := slot(i)
		dist = int(pos(i)-1-*s)&(portWindow-1) + 1
		*s = pos(i)
		return dist
	}
	equal := func(i, dist, limit int) (n int) {
		for n < limit && input[i+n] == input[i-dist+n] {
			n++
		}
		return n
	}
	literal := func() {
		c := input[i]
		tokens = append(tokens, token(c)|30<<10)
		ctx.hist.literalCodes[c]++
		i++
	}
	match := func(n, dist int) {
		symbol, extra := refSymbol(dist)
		tokens = append(tokens, token(254+n|symbol<<10|extra<<19))
		ctx.hist.literalCodes[254+n]++
		ctx.hist.distanceCodes[symbol]++
		i += n
	}

	if processed == 0 {
		literal()
	}
	for again := true; again && len(tokens) <= maxToken; again = again && i <= last {
		dist, dist1 := probe(i), probe(i+1)
		n, n1 := equal(i, dist, 8), equal(i+1, dist1, 8)
		s2, s3 := slot(i+2), slot(i+3)
		if n < 8 && n1 == 8 {
			literal()
			n, dist = n1, dist1
		}
		switch {
		case n == 8:
			// after a literal these two are one position too high
			*s2, *s3 = pos(i+2), pos(i+3)
			n = equal(i, dist, min(len(input)-i, 4128))
			if n <= 258 {
				match(n, dist)
				break
			}
			for {
				match(258, dist)
				n -= 258
				if len(tokens) >= maxToken {
					break
				}
				if n <= 262 {
					if n = min(n, 258); n >= 4 {
						match(n, dist)
					}
					break
				}
			}
			*slot(i - 8) = pos(i - 8)
			*slot(i - 6) = pos(i - 6)
			again = i < last
		case n >= 4:
			*s2, *s3 = pos(i+2), pos(i+3)
			match(n, dist)
		case n1 >= 4:
			*s2, *s3 = pos(i+2), pos(i+3)
			if i+1+n1 <= last {
				*slot(i + 4) = pos(i + 4)
			}
			literal()
			match(n1, dist1)
		default:
			a, b := input[i], input[i+1]
			tokens = append(tokens, token(a)|(31+token(b))<<10)
			ctx.hist.literalCodes[a]++
			ctx.hist.literalCodes[b]++
			i += 2
		}
	}
	return i, tokens
}

// refDecode appends the bytes that the tokens stand for.
func refDecode(out []byte, tokens []token) []byte {
	for _, t := range tokens {
		low, symbol, extra := int(t&1023), int(t>>10&511), int(t>>19)
		switch {
		case symbol == 30:
			out = append(out, byte(low))
		case symbol > 30:
			out = append(out, byte(low), byte(symbol-31))
		default:
			base := 1
			for s := 0; s < symbol; s++ {
				base += 1 << max(s/2-1, 0)
			}
			for n := low - 254; n > 0; n-- {
				out = append(out, out[len(out)-base-extra])
			}
		}
	}
	return out
}

var portRuns = []int{4, 5, 6, 7, 8, 9, 10, 11, 12, 15, 16, 17, 31, 32, 33, 39, 40, 41, 72, 73, 100, 200, 257, 258, 259, 260, 261, 262, 263, 264, 300,
	516, 517, 519, 520, 521, 524, 774, 780, 1032, 1040, 4126, 4127, 4128, 4129, 4130, 4131, 4140, 4500, 9000}

// portFill makes compressible data of several kinds.
func portFill(rng *rand.Rand, s []byte, kind int) {
	alphabet := []int{1, 2, 3, 5, 16, 256}[rng.IntN(6)]
	step := rng.IntN(255) | 1
	symbol := func() byte { return byte(rng.IntN(alphabet) * step) }
	length := func() int {
		if rng.IntN(2) == 0 {
			return 1 + rng.IntN(12)
		}
		return portRuns[rng.IntN(len(portRuns))]
	}
	if kind == 4 {
		for i := range s {
			s[i] = byte(step)
		}
		return
	}
	for i := 0; i < len(s); {
		n := min(length(), len(s)-i)
		switch {
		case kind == 1: // runs
			c := byte(rng.Uint32())
			for j := 0; j < n; j++ {
				s[i+j] = c
			}
		case kind == 2 && i > 0 && rng.IntN(4) > 0: // copies from any distance
			d := 1 + rng.IntN(i)
			if rng.IntN(2) == 0 {
				d = min(i, 1+rng.IntN(20))
			} else if rng.IntN(4) == 0 {
				d = min(i, portWindow-3+rng.IntN(6))
			}
			for j := 0; j < n; j++ {
				s[i+j] = s[i+j-d]
			}
		case kind == 3: // words
			word := uint32(rng.IntN(300)) * 0x9E3779B1
			n = min(2+int(word>>28), len(s)-i)
			for j := 0; j < n; j++ {
				s[i+j] = 'a' + byte(bits.RotateLeft32(word, 5*j)&15)
			}
		default:
			n = min(n, 40)
			for j := 0; j < n; j++ {
				s[i+j] = symbol()
			}
		}
		i += n
	}
}

func TestPort(t *testing.T) {
	golden.SlackAMD64(64) // the original loads up to 3 bytes behind the input
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		k := 0
		// history bytes come before the start, the rest arrives in the given number of calls
		check := func(group string, kind, processed, history, n, calls int, limited bool) {
			k++
			data := make([]byte, history+n)
			portFill(rng, data, kind)
			ctx, want := golden.New[level1context](k), new(level1context)
			for i := range want.hist.literalCodes {
				want.hist.literalCodes[i] = rng.Uint32()
			}
			for i := range want.hist.distanceCodes {
				want.hist.distanceCodes[i] = rng.Uint32()
			}
			want.windowLevel = int(rng.Uint32())
			*ctx = *want
			from, at := 0, history // input[0] and the next position in data
			for call := 1; call <= calls; call++ {
				to := len(data)
				if call < calls {
					to = at + rng.IntN(len(data)-at+1)
				}
				in := golden.Place[byte](k+k/2, to-from)
				copy(in, data[from:to])
				offset := at - from
				have := rng.IntN(4) * rng.IntN(5)
				maxToken := have + len(in) - offset
				if limited {
					maxToken = have - 1 + rng.IntN(20)
				}
				if limited && kind != 4 {
					maxToken = max(have-1, 0) + rng.IntN(1+rng.IntN(min(400, 2+maxToken-have)))
				}
				tokens := golden.Place[token](k, max(maxToken+2, have+1))
				for i := range tokens {
					tokens[i] = token(rng.Uint32())
				}
				wantTokens := append([]token(nil), tokens...)
				wantOffset, wantUsed := refLz77(want, in, processed, offset, wantTokens[:have], maxToken)
				if out := refDecode(append([]byte(nil), in[:offset]...), wantUsed[have:]); string(out) != string(in[:wantOffset]) {
					t.Fatalf("%s: the reference tokens do not decode to the input", group)
				}

				c := rec.Case(im.Name, group, ctx, in, processed, offset, have, tokens, maxToken)
				gotOffset, gotUsed := im.Fn(ctx, in, processed, offset, tokens[:have], maxToken)
				if gotOffset != wantOffset || len(gotUsed) != len(wantUsed) || cap(gotUsed) != cap(tokens) || &gotUsed[:1][0] != &tokens[0] {
					t.Fatalf("%s %s kind=%d: offset %d, %d tokens, want %d, %d", im.Name, group, kind, gotOffset, len(gotUsed), wantOffset, len(wantUsed))
				}
				if d := golden.Diff(tokens, wantTokens); d != "" {
					t.Fatalf("%s %s kind=%d: tokens %s", im.Name, group, kind, d)
				}
				if d := golden.Diff(ctx.table[:], want.table[:]); d != "" {
					t.Fatalf("%s %s kind=%d: table %s", im.Name, group, kind, d)
				}
				if *ctx != *want {
					t.Fatalf("%s %s kind=%d: histogram differs", im.Name, group, kind)
				}
				c.Out(ctx, tokens, gotOffset, len(gotUsed))

				processed += gotOffset - offset
				at += gotOffset - offset
				from += rng.IntN(max(0, offset+gotOffset-offset-min(processed, portWindow)) + 1)
			}
		}
		for n := 0; n < 48; n++ {
			check(fmt.Sprint("n", n), n&1, 0, 0, n, 1, false)
		}
		for n := 16; n < 48; n++ {
			check(fmt.Sprint("n", n), n&3, 3+n, 3+n, n, 1, n&7 == 0)
		}
		for n := 16; n < 64; n += 1 + n/32 { // a stream starts behind bytes that it does not use
			check(fmt.Sprint("offset", n), n%5, 0, 1+n%7, n, 1, n%3 == 0)
		}
		for i := 0; i < 48; i++ {
			check(fmt.Sprint("stream", i&15), i&3, 0, 0, 100+rng.IntN(3000), 1+i%5, i%3 == 0)
		}
		for i := 0; i < 8; i++ {
			check(fmt.Sprint("large", i), i&3, 0, 0, 9000+rng.IntN(3000), 1+i%3, i&4 != 0)
		}
		for i := 0; i < 24; i++ { // the tokens run out within a long match
			check(fmt.Sprint("limit", i), 4, 0, 0, 1000+rng.IntN(5000), 1, true)
		}
		for i := 0; i < 12; i++ { // the longest match, 4128 bytes, and what follows it
			check(fmt.Sprint("cap", i), 4, 0, 0, 4126+i*i, 1, false)
		}
		for i := 0; i < 4; i++ { // positions pass 65536, matches from the whole window
			check(fmt.Sprint("wrap", i), 2-i&1, 1<<16*(1+i)-rng.IntN(3000), portWindow+rng.IntN(100), 6000, 2, false)
		}
	})
}

// goLz77 is lz77 of github.com/intel/fastgo, compress/flate/internal/deflate/lz77.go,
// the pure Go fallback of the original package. It is the baseline of the benchmark. It uses another hash
// function and looks at one position per step, so its tokens differ.
//
// Copyright (c) 2024, Intel Corporation.
// SPDX-License-Identifier: BSD-3-Clause
func goLz77(table []uint16, mask uint32, historySize int, hist *histogram, input []byte, processed int, offset int, tokens []token, maxToken int) (nOffset int, ntokens []token) {
	hash4 := func(data uint32) uint32 {
		const prime = 0xB2D06057
		h := uint64(data)
		h *= prime
		h >>= 16
		h *= prime
		h >>= 16
		return uint32(h)
	}
	loadU32 := func(i int) uint32 { return binary.LittleEndian.Uint32(input[i:]) }
	loadU64 := func(i int) uint64 { return binary.LittleEndian.Uint64(input[i:]) }
	relative := processed - offset
	end := len(input) - 8
	for offset < end {
		fourBytes := loadU32(offset)
		hash := hash4(fourBytes) & mask
		dist := uint32(uint16(relative+offset) - table[hash])
		table[hash] = uint16(offset + relative)
		if dist-1 < uint32(historySize) {
			prev := offset - int(dist)
			matchLength := 0
			for limit := min(end-offset, 258); ; {
				if test := loadU64(prev+matchLength) ^ loadU64(offset+matchLength); test != 0 {
					matchLength += bits.TrailingZeros64(test) / 8
					break
				}
				if matchLength += 8; matchLength+8 > limit {
					break
				}
			}
			if matchLength >= 4 {
				for i := 1; i < 3; i++ {
					table[hash4(loadU32(offset+i))&mask] = uint16(relative + offset + i)
				}
				distSymbol, extraBits := dist-1, uint32(0)
				if dist > 2 {
					numExtraBits := uint32(bits.Len32(dist-1) - 2)
					extraBits = (dist - 1) & (1<<numExtraBits - 1)
					distSymbol = (dist-1)>>numExtraBits + 2*numExtraBits
				}
				tokens = append(tokens, token(uint32(matchLength+254)|distSymbol<<10|extraBits<<19))
				offset += matchLength
				hist.literalCodes[matchLength+254]++
				hist.distanceCodes[distSymbol]++
				if len(tokens) > maxToken {
					return offset, tokens
				}
				continue
			}
		}
		offset++
		lit := fourBytes & 0xff
		tokens = append(tokens, token(lit|30<<10))
		hist.literalCodes[lit]++
		if len(tokens) > maxToken {
			return offset, tokens
		}
	}
	return offset, tokens
}

// portText returns log lines with many short and some longer matches.
func portText(rng *rand.Rand, n int) (s []byte) {
	words := make([]string, 3000)
	for i := range words {
		w := make([]byte, 2+rng.IntN(9))
		for j := range w {
			w[j] = "etaoinshrdlucmfwypvbgkjqxz"[min(rng.IntN(26), rng.IntN(26))]
		}
		words[i] = string(w)
	}
	for i := 0; len(s) < n; i++ {
		s = fmt.Appendf(s, "2026-06-03T%02d:%02d:%02dZ level=%d id=%08x msg=\"", i>>12%24, i>>6%60, i%60, rng.IntN(3), rng.Uint32())
		for j := rng.IntN(20); j >= 0; j-- {
			s = append(append(s, words[min(rng.IntN(3000), rng.IntN(3000), rng.IntN(3000))]...), ' ')
		}
		s = append(s, "\"\n"...)
	}
	return s[:n]
}

// portOther is set on arm64, for the benchmark only.
var portOther func(ctx *level1context, input []byte, processed, offset int, tokens []token, maxToken int) int

func BenchmarkPort(b *testing.B) {
	const total, chunk = 1 << 21, 1 << 14
	for _, kind := range []string{"text", "copies", "runs", "random"} {
		rng := golden.NewRand(2)
		data := make([]byte, total)
		switch kind {
		case "text":
			data = portText(rng, total)
		case "copies":
			portFill(rng, data, 2)
		case "runs":
			portFill(rng, data, 1)
		case "random":
			golden.Fill(rng, data)
		}
		ctx := new(level1context)
		tokens := make([]token, 0, 1<<15)
		// One stream in chunks: the window slides over the data and starts again at its end.
		stream := func(N int, call func(input []byte, processed, offset int) int) {
			processed, at := portWindow, portWindow
			for i := 0; i < N; i++ {
				if at+chunk > total {
					at = portWindow
				}
				n := call(data[at-portWindow:at+chunk], processed, portWindow) - portWindow
				processed += n
				at += n
			}
		}
		label := "data=" + kind
		golden.Bench(b, impls, label, chunk, func(fn portFn, N int) {
			stream(N, func(input []byte, processed, offset int) int {
				n, _ := fn(ctx, input, processed, offset, tokens, 1<<15-4)
				return n
			})
		})
		golden.Ref(b, "go", label, chunk, func(N int) {
			stream(N, func(input []byte, processed, offset int) int {
				n, _ := goLz77(ctx.table[:], uint32(len(ctx.table)-1), portWindow, &ctx.hist, input, processed, offset, tokens, 1<<15-4)
				return n
			})
		})
		if portOther != nil {
			golden.Ref(b, "asm:fastgo", label, chunk, func(N int) {
				stream(N, func(input []byte, processed, offset int) int {
					return portOther(ctx, input, processed, offset, tokens, 1<<15-4)
				})
			})
		}
	}
}
