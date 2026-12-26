//go:build arm64 || plan9_record

package simdjson

import (
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"

	"plan9asm/internal/golden"
)

type portSliceFn = func(buf []byte, prev_iter_ends_odd_backslash *uint64,
	prev_iter_inside_quote, error_mask *uint64,
	prev_iter_ends_pseudo_pred *uint64,
	indexes *[indexSize]uint32, index *int, carried *uint64, position *uint64,
	ndjson uint64) (processed uint64)

type refState struct {
	odd, inside, err, pseudo uint64
	index                    int
	carried, position        uint64
}

// refSlice is a scanner that looks at one byte at a time.
func refSlice(buf []byte, st *refState, indexes []uint32, ndjson bool) (processed uint64) {
	for off := 0; off < len(buf); off += 64 {
		for i := 0; i < 64; i++ {
			b := byte(' ')
			if off+i < len(buf) {
				b = buf[off+i]
			}
			escaped := st.odd == 1
			st.odd = 0
			if b == '\\' && !escaped {
				st.odd = 1
			}
			quote := b == '"' && !escaped
			if quote {
				st.inside = ^st.inside
			}
			inside := st.inside != 0
			if inside && b < 0x20 {
				st.err |= 1 << i
			}
			space := strings.IndexByte(" \t\n\r", b) >= 0
			structural := strings.IndexByte("{}[]:,", b) >= 0 && !inside
			after := st.pseudo == 1
			st.pseudo = 0
			if quote || space || structural {
				st.pseudo = 1
			}
			yes := quote && inside || !quote && !inside && (structural || after && !space)
			if ndjson && b == '\n' && !inside {
				yes = true
			}
			st.carried++
			if yes {
				indexes[st.index] = uint32(st.carried)
				st.index++
				st.position += st.carried
				st.carried = 0
			}
		}
		if st.index >= indexSizeWithSafetyBuffer {
			return uint64(min(off+64, len(buf)))
		}
	}
	return uint64(len(buf))
}

// portJSON returns n bytes that look like JSON; density 0 has long strings,
// 1 is minified, 2 has many short tokens, 3 is indented.
func portJSON(rng *rand.Rand, n, density int) []byte {
	var b []byte
	for len(b) < n {
		switch density {
		case 0:
			b = append(b, '"')
			for k := rng.IntN(200); k >= 0; k-- {
				b = append(b, ' '+byte(rng.IntN(95)))
				if c := b[len(b)-1]; c == '"' || c == '\\' {
					b[len(b)-1] = '\\'
					b = append(b, c)
				}
			}
			b = append(b, `",`...)
		case 1:
			b = fmt.Appendf(b, `"%s":%d,"%s":{"id":%d,"%s":true},`, "abcdefghijklmno"[:1+rng.IntN(14)], rng.IntN(1<<rng.IntN(30)),
				"some text, with: more"[:rng.IntN(21)], rng.IntN(1000), "ABCDEFGHIJK"[:rng.IntN(11)])
		case 2:
			b = fmt.Appendf(b, `[%d,%d,[],{}],`, rng.IntN(10), rng.IntN(100))
		case 3:
			b = fmt.Appendf(b, "%s\"%s\": %d,\n", "              "[:rng.IntN(14)], "abcdefghijklmno"[:1+rng.IntN(14)], rng.IntN(1<<rng.IntN(30)))
		}
	}
	return b[:n]
}

func TestPortSlice(t *testing.T) {
	// the original reads whole vectors at the end
	golden.SlackAMD64(64)
	defer golden.SlackAMD64(0)
	rec := golden.Open(t, "slice")
	golden.Each(t, sliceImpls, func(im golden.Impl[portSliceFn]) {
		rng := golden.NewRand(5)
		k := 0
		check := func(group string, text []byte, st refState, ndjson uint64) {
			k++
			x := golden.Place[byte](k, len(text))
			copy(x, text)
			base := golden.New[[indexSize]uint32](k)
			odd, inside, err, pseudo := golden.New[uint64](k), golden.New[uint64](k), golden.New[uint64](k), golden.New[uint64](k)
			carried, position, index := golden.New[uint64](k), golden.New[uint64](k), golden.New[int](k)
			*odd, *inside, *err, *pseudo, *index, *carried, *position = st.odd, st.inside, st.err, st.pseudo, st.index, st.carried, st.position
			from := st.index
			want := append([]uint32(nil), base[:]...)
			processed := refSlice(x, &st, want, ndjson != 0)
			c := rec.Case(im.Name, group, x, odd, inside, err, pseudo, index, carried, position, ndjson)
			got := im.Fn(x, odd, inside, err, pseudo, base, index, carried, position, ndjson)
			after := refState{*odd, *inside, *err, *pseudo, *index, *carried, *position}
			if got != processed || after != st {
				t.Fatalf("%s %s %q ndjson=%d: processed %d state %+v, want %d %+v", im.Name, group, x, ndjson, got, after, processed, st)
			}
			// the eight entries after the last one are unspecified
			if d := golden.Diff(base[:*index], want[:*index]) + golden.Diff(base[min(*index+8, indexSize):], want[min(*index+8, indexSize):]); d != "" {
				t.Fatalf("%s %s %q ndjson=%d: %s", im.Name, group, x, ndjson, d)
			}
			c.Out(got, odd, inside, err, pseudo, index, carried, position, base[from:*index])
		}
		start := refState{pseudo: 1, position: ^uint64(0)}
		random := func(i int) refState {
			return refState{odd: uint64(i & 1), inside: -uint64(i >> 1 & 1), err: rng.Uint64() & rng.Uint64() & rng.Uint64(),
				pseudo: uint64(i >> 2 & 1), index: rng.IntN(1300), carried: rng.Uint64N(100), position: rng.Uint64()}
		}
		// all lengths of the last block, with noise made of the bytes that matter
		const chars = "\"\"\\\\\\ \t\n\r{}[]:,\x00\x1f\x0b\x1a\x0c\x1b!#]}\x7f\x80\x8a\xa0\xadab1"
		for n := 1; n <= 200; n++ {
			text := make([]byte, n)
			for i := range text {
				text[i] = chars[rng.IntN(len(chars))]
				if n%4 == 0 && rng.IntN(3) > 0 {
					text[i] = 'x'
				}
				if n%8 == 1 { // no change of the quote state
					text[i] = chars[2+rng.IntN(len(chars)-2)]
				}
			}
			check(fmt.Sprint("noise", n/20), text, random(rng.IntN(8)), uint64(n&1))
		}
		// texts in pieces, the state is passed on
		for i := 0; i < 32; i++ {
			check(fmt.Sprint("json", i%4), portJSON(rng, 64*rng.IntN(12)+1+rng.IntN(64)*(i&1), i%4), start, uint64(i>>2&1))
		}
		// the output becomes full: before, in and after the last whole block
		for i := 0; i < 24; i++ {
			st := start
			st.index = indexSizeWithSafetyBuffer - 1 - i%8*9
			check("full", []byte(strings.Repeat("[1", 32*(1+i%3)+i)), st, 0)
			check("full", []byte(strings.Repeat("[,", 32*(1+i%3)+i)), st, 0)
		}
		check("exactly full", []byte(strings.Repeat("[", 200)), refState{index: indexSizeWithSafetyBuffer - 128}, 0)
		check("not quite full", []byte(strings.Repeat("[", 200)), refState{index: indexSizeWithSafetyBuffer - 129}, 0)
		// backslashes up to and across the ends of the first and second block, then a quote
		for i := 0; i < 48; i++ {
			end := 64*(1+i&1) - i>>1&1 + i>>3
			run := i >> 1 & 3
			check("escape", []byte(strings.Repeat(" ", end-run)+strings.Repeat("\\", run)+`"a" , "b"`), start, 0)
		}
		// no bits at all over several blocks
		check("blank", []byte(strings.Repeat(" ", 300)), start, 1)
		check("string", []byte("\""+strings.Repeat("\\\\,\\\"", 60)), start, 1)
	})
}

// goSlice is the fastest plain Go version: masks eight bytes at a time.
func goSlice(buf []byte, odd, inside, errorMask, pseudo *uint64, indexes *[indexSize]uint32, index *int, carried, position *uint64, ndjson uint64) uint64 {
	const m, one = 0x7f7f7f7f7f7f7f7f, 0x0101010101010101
	for off := 0; off < len(buf); off += 64 {
		var tail [64]byte
		b := buf[off:]
		if len(b) < 64 {
			copy(tail[:], strings.Repeat(" ", 64))
			copy(tail[:], b)
			b = tail[:]
		}
		b = b[:64]
		var bs, q, low, ws, st, nl uint64
		for i := 56; i >= 0; i -= 8 {
			x := binary.LittleEndian.Uint64(b[i:])
			eq := func(x uint64, c byte) uint64 { // 0x80 in each equal byte
				x ^= one * uint64(c)
				return ^(x&m + m | x | m)
			}
			pack := func(x uint64) uint64 { return x >> 7 * 0x0102040810204080 >> 56 }
			n := eq(x, '\n')
			bs = bs<<8 | pack(eq(x, '\\'))
			q = q<<8 | pack(eq(x, '"'))
			low = low<<8 | pack(eq(x&(one*0xe0), 0))
			ws = ws<<8 | pack(eq(x, ' ')|eq(x, '\t')|n|eq(x, '\r'))
			y := x | one*0x20
			st = st<<8 | pack(eq(y, '{')|eq(y, '}')|eq(x, ',')|eq(x, ':'))
			nl = nl<<8 | pack(n)
		}
		const alt = 0xaaaaaaaaaaaaaaaa
		s := bs &^ *odd
		esc := (s<<1 | alt) - s ^ alt
		q &^= (esc ^ *odd) &^ bs
		*odd = esc & bs >> 63
		mask := q
		for k := 1; k < 64; k *= 2 {
			mask ^= mask << k
		}
		mask ^= *inside
		*inside = uint64(int64(mask) >> 63)
		*errorMask |= low & mask
		f := st&^mask | q
		p := f | ws
		r := (f | (p<<1|*pseudo)&^(ws|mask)) & (mask | ^q)
		*pseudo = p >> 63
		if ndjson != 0 {
			r |= nl &^ mask
		}
		c := int(*carried)
		goFlat(indexes, index, r, &c, position)
		*carried = uint64(c)
		if *index >= indexSizeWithSafetyBuffer {
			return uint64(min(off+64, len(buf)))
		}
	}
	return uint64(len(buf))
}

func TestGoSlice(t *testing.T) {
	rng := golden.NewRand(6)
	for i := 0; i < 40; i++ {
		x := portJSON(rng, 1+rng.IntN(5000), i%4)
		st := refState{pseudo: 1}
		got := st
		var b1, b2 [indexSize]uint32
		p := refSlice(x, &st, b1[:], i&4 > 0)
		q := goSlice(x, &got.odd, &got.inside, &got.err, &got.pseudo, &b2, &got.index, &got.carried, &got.position, uint64(i&4))
		if p != q || st != got || b1 != b2 {
			t.Fatal(i, p, q, st, got)
		}
	}
}

func BenchmarkPortSlice(b *testing.B) {
	rng := golden.NewRand(7)
	index := new([indexSize]uint32)
	for kind, name := range []string{"strings", "minified", "short", "indented"} {
		for _, n := range []int{100, 1 << 18} {
			x := portJSON(rng, 1<<18, kind)
			label := fmt.Sprintf("%s n=%d", name, n)
			run := func(fn portSliceFn, N int) {
				var odd, inside, err, pseudo, carried, position uint64
				var at int
				for i := 0; i < N; i++ {
					rest := x[:n]
					if n < len(x) {
						rest = x[i*n%(len(x)-n):][:n]
					}
					for len(rest) > 0 { // one buffer after the other, as the parser does
						at = 0
						rest = rest[fn(rest, &odd, &inside, &err, &pseudo, index, &at, &carried, &position, 0):]
					}
				}
			}
			golden.Bench(b, sliceImpls, label, n, run)
			golden.Ref(b, "go", label, n, func(N int) { run(goSlice, N) })
		}
	}
}
