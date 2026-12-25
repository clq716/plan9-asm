package s2

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"testing"

	upstream "plan9asm/amd64_arm64_opt/cvtLZ4sBlockSnappyAsm/upstream"
	"plan9asm/amd64_arm64_opt/internal/check"
)

type optFn = func(dst []byte, src []byte) (uncompressed int, dstUsed int)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialCvtLZ4sBlockSnappyAsm)},
	{Name: "opt", Need: "sve", Fn: cvtLZ4sBlockSnappyAsm},
}

const (
	minMatch = 3     // what a match length of 0 stands for
	noMatch  = true  // it stands for no match and has no offset
	repeats  = false // the output may use repeat codes
)

// token appends one LZ4 sequence. length 0: the last one, without a match.
func token(dst, lit []byte, offset, length int) []byte {
	more := func(n int) {
		for ; n >= 255; n -= 255 {
			dst = append(dst, 255)
		}
		dst = append(dst, byte(n))
	}
	ll, ml := len(lit), 0
	if length > 0 {
		ml = length - minMatch
	}
	dst = append(dst, byte(min(ll, 15)<<4|min(ml, 15)))
	if ll >= 15 {
		more(ll - 15)
	}
	dst = append(dst, lit...)
	if length > 0 && (ml > 0 || !noMatch) {
		dst = append(dst, byte(offset), byte(offset>>8))
		if ml >= 15 {
			more(ml - 15)
		}
	}
	return dst
}

// unlz4 decodes a valid block.
func unlz4(src []byte) (dst []byte) {
	for s := 0; ; {
		ll, ml := int(src[s]>>4), int(src[s]&15)
		s++
		more := func(n *int) {
			for v := byte(255); v == 255; s++ {
				v = src[s]
				*n += int(v)
			}
		}
		if ll == 15 {
			more(&ll)
		}
		dst = append(dst, src[s:s+ll]...)
		s += ll
		if s == len(src) {
			return dst
		}
		if noMatch && ml == 0 {
			continue
		}
		offset := int(src[s]) | int(src[s+1])<<8
		s += 2
		if ml == 15 {
			more(&ml)
		}
		for ml += minMatch; ml > 0; ml-- {
			dst = append(dst, dst[len(dst)-offset])
		}
	}
}

// uns2 decodes an S2 block without its length.
func uns2(src []byte) (dst []byte, ok bool) {
	offset := 0
	for s := 0; s < len(src); {
		t := int(src[s])
		s++
		number := func(n int) (v int) {
			for i := 0; i < n; i++ {
				v |= int(src[s]) << (8 * i)
				s++
			}
			return v
		}
		length, o := 0, 0
		switch t & 3 {
		case 0:
			length = t >> 2
			if length >= 60 {
				length = number(length - 59)
			}
			length++
			dst = append(dst, src[s:s+length]...)
			s += length
			continue
		case 1:
			length, o = t>>2&7, t>>5<<8|number(1)
			if o == 0 { // the last offset again
				if !repeats {
					return dst, false
				}
				switch length {
				case 5:
					length = number(1) + 4
				case 6:
					length = number(2) + 1<<8
				case 7:
					length = number(3) + 1<<16
				}
				o = offset
			}
			length += 4
		case 2:
			length, o = t>>2+1, number(2)
		case 3:
			length, o = t>>2+1, number(4)
		}
		offset = o
		if o == 0 || o > len(dst) {
			return dst, false
		}
		for ; length > 0; length-- {
			dst = append(dst, dst[len(dst)-o])
		}
	}
	return dst, true
}

// randomBlock returns sequences with lengths around all limits, and room for the result.
// With bad > 0 one of about that many offsets is wrong.
func randomBlock(rng *rand.Rand, n, bad int) (src []byte, room int) {
	size, last := 0, 0
	for i := 0; i < n; i++ {
		ll := rng.IntN(16)
		switch rng.IntN(12) {
		case 0:
			ll = 14 + rng.IntN(60)
		case 1:
			ll = 60 + rng.IntN(250)
		case 2, 3, 4, 5:
			ll = 0
		}
		if size == 0 {
			ll++
		}
		lit := make([]byte, ll)
		check.Fill(rng, lit)
		length := 4 + rng.IntN(16)
		switch rng.IntN(12) {
		case 0:
			length = 16 + rng.IntN(60)
		case 1:
			length = 255 + rng.IntN(70)
		case 2:
			length = 4 + rng.IntN(1<<rng.IntN(18))
		}
		size += ll
		offset := 1 + rng.IntN(min(size, 1<<(1+rng.IntN(16)), 65535))
		if last > 0 && rng.IntN(4) == 0 {
			offset = last
		}
		if bad > 0 && rng.IntN(bad) == 0 {
			offset = [3]int{0, min(size+1, 65535), min(size+rng.IntN(100), 65535)}[rng.IntN(3)]
		}
		if noMatch && rng.IntN(9) == 0 {
			length = minMatch
		} else {
			size += length
			last = offset
		}
		src = token(src, lit, offset, length)
	}
	lit := make([]byte, rng.IntN(1<<rng.IntN(8)))
	check.Fill(rng, lit)
	src = token(src, lit, 0, 0)
	return src, 2*len(src) + 300 + size/20
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		// Returns the size of the output, the result must be right if valid is set.
		one := func(group string, src []byte, room int, valid bool, k int) int {
			in := check.Place[byte](k/2, len(src))
			copy(in, src)
			dst := check.Place[byte](k, room)
			c := rec.Case(im.Name, group, in, room)
			got, used := im.Fn(dst, in)
			if got < 0 {
				used = 0 // left alone
			}
			if valid && got < 0 {
				t.Fatalf("%s %s: error %d", im.Name, group, got)
			}
			if got >= 0 && got < 1<<20 {
				want := unlz4(src)
				back, ok := uns2(dst[:used])
				if !ok || got != len(want) || !bytes.Equal(back, want) {
					t.Fatalf("%s %s: size %d want %d, %s", im.Name, group, got, len(want), check.Diff(back, want))
				}
			}
			c.Out(got, used, dst[:used])
			return used
		}
		for k := 0; k < 300; k++ {
			src, room := randomBlock(rng, rng.IntN(1+k%12), 0)
			used := one("valid", src, room+len(src)*(k%7), true, k)
			// The room and the source end everywhere.
			one("small dst", src, 8+rng.IntN(used+24), false, k)
			one("small dst", src, used+rng.IntN(24), false, k+1)
			one("short src", src[:1+rng.IntN(len(src))], room, false, k)
			src, room = randomBlock(rng, 1+rng.IntN(12), 6)
			one("wrong offset", src, room, false, k)
			junk := make([]byte, 1+rng.IntN(60))
			check.Fill(rng, junk)
			one("junk", junk, rng.IntN(500)+8, false, k)
		}
		// Every length and form of one match behind every kind of a match.
		lit := make([]byte, 5000)
		check.Fill(rng, lit)
		for k, base := range []int{4, 60, 259, 65500, 65536 + 256 + 40, 1<<24 + 65536 - 10, 2*(1<<24+65536) - 20} {
			if !repeats && base > 1<<20 {
				break
			}
			for i := 0; i < 28; i++ {
				first := []int{1, 100, 2047, 2048, 4999}[rng.IntN(5)]
				second := first
				if i%2 == 0 {
					second = []int{1, 100, 2047, 2048, 4999}[rng.IntN(5)]
				}
				src := token(nil, lit, first, 5+rng.IntN(20))
				src = token(src, lit[:rng.IntN(3)], second, base+i)
				src = token(src, lit[:rng.IntN(20)], 0, 0)
				used := one(fmt.Sprint("match ", base), src, 2*len(src)+20000, true, k+i)
				one(fmt.Sprint("match ", base), src, used-rng.IntN(30), false, k+i)
				if base > 1<<20 {
					i += 6
				}
			}
		}
		for i, n := range []int{255, 256, 257, 270, 271, 4096, 65535, 65536, 65537, 70001} {
			big := make([]byte, n)
			check.Fill(rng, big)
			src := token(token(nil, big, 1, 9), big[:n/3], 0, 0)
			one("literals", src, 2*n, true, i)
			one("literals", src, n+rng.IntN(20), false, i)
		}
	})
}

// A run of literals with four bytes of length.
func TestLarge(t *testing.T) {
	const n = 1<<24 + 77
	lit := make([]byte, n)
	for i := 0; i < n; i += 251 {
		lit[i] = byte(i >> 7)
	}
	src := token(nil, lit, 0, 0)
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		dst := make([]byte, n+16)
		c := rec.Case(im.Name, "large", n)
		got, used := im.Fn(dst, src)
		if got != n || used != n+5 || !bytes.Equal(dst[5:used], lit) {
			t.Fatalf("%s: %d %d", im.Name, got, used)
		}
		c.Out(got, used, dst[:5])
	})
}

// text returns n bytes that compress like English prose: words from a fixed vocabulary with Zipf frequencies.
func text(rng *rand.Rand, n int) []byte {
	const letters = "eeeeeeeeeeeetttttttttaaaaaaaaoooooooiiiiiiinnnnnnnsssssshhhhhhrrrrrrddddlllluuucccmmmwwwffggyyppbbvk"
	words := make([][]byte, 6000)
	for i := range words {
		w := make([]byte, 0, 12)
		l := 1 + rng.IntN(4) + rng.IntN(4)
		if i > 200 {
			l += 1 + rng.IntN(5)
		}
		for len(w) < l {
			w = append(w, letters[rng.IntN(len(letters))])
		}
		words[i] = w
	}
	z := rand.NewZipf(rng, 1.1, 6, uint64(len(words)-1))
	out := make([]byte, 0, n+32)
	line, up := 0, true
	for len(out) < n {
		w := words[z.Uint64()]
		s := len(out)
		out = append(out, w...)
		if up {
			out[s] -= 32
			up = false
		}
		line += len(w) + 1
		switch rng.IntN(16) {
		case 0:
			out = append(out, ',')
		case 1:
			out = append(out, '.')
			up = true
		}
		if line > 70 {
			out = append(out, '\n')
			line = 0
		} else {
			out = append(out, ' ')
		}
	}
	return out[:n]
}

// records returns n bytes of JSON lines, as in logs.
func records(rng *rand.Rand, n int) []byte {
	level := []string{"info", "info", "info", "warning", "error", "debug"}
	path := []string{"/api/v1/items", "/api/v1/users/profile", "/login", "/static/app.js", "/api/v2/search"}
	var out []byte
	num := func(v int) {
		var b [20]byte
		i := len(b)
		for {
			i--
			b[i] = byte('0' + v%10)
			v /= 10
			if v == 0 {
				break
			}
		}
		out = append(out, b[i:]...)
	}
	ts := 1700000000000
	for len(out) < n {
		ts += rng.IntN(5000)
		out = append(out, `{"time":`...)
		num(ts)
		out = append(out, `,"level":"`...)
		out = append(out, level[rng.IntN(len(level))]...)
		out = append(out, `","path":"`...)
		out = append(out, path[rng.IntN(len(path))]...)
		out = append(out, `","status":`...)
		num([]int{200, 200, 200, 304, 404, 500}[rng.IntN(6)])
		out = append(out, `,"user":`...)
		num(rng.IntN(100000))
		out = append(out, `,"ms":`...)
		num(rng.IntN(1 << rng.IntN(12)))
		out = append(out, "}\n"...)
	}
	return out[:n]
}

// table returns n bytes of records of 24 bytes with counters, small numbers and flags.
func table(rng *rand.Rand, n int) (out []byte) {
	id, price := uint32(rng.IntN(1<<30)), uint32(1<<20)
	for len(out) < n {
		id += 1 + uint32(rng.IntN(3))
		price += uint32(rng.IntN(200)) - 100
		k := uint32(rng.IntN(50))
		out = append(out, byte(id), byte(id>>8), byte(id>>16), byte(id>>24), 0, 0, 0, 0,
			byte(price), byte(price>>8), byte(price>>16), byte(price>>24), byte(k), 0, 1, 0,
			byte(rng.IntN(1<<rng.IntN(9))), byte(rng.IntN(4)), 0, 0, 0xff, 0xff, 0, byte(rng.IntN(2)))
	}
	return out[:n]
}

// lz4 compresses src greedily.
func lz4(src []byte) (dst []byte) {
	var table [1 << 13]int
	load := func(i int) uint32 {
		return uint32(src[i]) | uint32(src[i+1])<<8 | uint32(src[i+2])<<16 | uint32(src[i+3])<<24
	}
	next, s, miss := 0, 1, 0
	for s+12 < len(src) {
		h := load(s) * 2654435761 >> 19
		c := table[h]
		table[h] = s
		if s-c > 65535 || load(c) != load(s) {
			miss++
			s += 1 + miss>>6
			continue
		}
		miss = 0
		for s > next && c > 0 && src[s-1] == src[c-1] {
			s--
			c--
		}
		n := 4
		for s+n < len(src)-5 && src[s+n] == src[c+n] {
			n++
		}
		dst = token(dst, src[next:s], s-c, n)
		s += n
		next = s
		if s+12 < len(src) {
			table[load(s-2)*2654435761>>19] = s - 2
		}
	}
	return token(dst, src[next:], 0, 0)
}

func BenchmarkOpt(b *testing.B) {
	rng := check.NewRand(5)
	random := make([]byte, 1<<16)
	check.Fill(rng, random)
	for _, d := range []struct {
		name  string
		data  []byte
		block int
	}{
		{"text 64K", text(rng, 1<<16), 1 << 16},
		{"text 4K", text(rng, 1<<17), 1 << 12},
		{"records 64K", records(rng, 1<<16), 1 << 16},
		{"records 4K", records(rng, 1<<17), 1 << 12},
		{"table 64K", table(rng, 1<<16), 1 << 16},
		{"random 64K", random, 1 << 16},
	} {
		var src [][]byte // many blocks, so that the branches cannot be learned by heart
		for p := 0; p < len(d.data); p += d.block {
			src = append(src, lz4(d.data[p:p+d.block]))
		}
		dst := make([]byte, 2*d.block+100)
		check.Bench(b, impls, d.name, d.block, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(dst, src[i%len(src)])
			}
		})
	}
	// Sequences that have little to do with data, as in the benchmark of the corpus.
	src, _ := randomBlock(rng, 400, 0)
	dst := make([]byte, 1<<20)
	check.Bench(b, impls, "random sequences", len(src), func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn(dst, src)
		}
	})
}
