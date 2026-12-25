package s2

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"sync"
	"testing"

	upstream "plan9asm/amd64_arm64_opt/encodeSnappyBetterBlockAsm/upstream"
	"plan9asm/amd64_arm64_opt/internal/check"
)

type table = [589824]byte

type optFn = func(dst []byte, src []byte, tmp *table) int

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialEncodeSnappyBetterBlockAsm)},
	{Name: "opt", Need: "sve", Fn: encodeSnappyBetterBlockAsm},
}

const (
	limit   = 1 << 18 // longest input of the tests
	repeats = false   // the output may use repeat codes

	prime        = 58295818150454627 // of the hash
	hashBytes    = 7                 // so many bytes are hashed
	tableBits    = 17
	positionBits = 24         // of a table entry, above them are bits of the product
	shortPrime   = 2654435761 // the table for short matches uses 4 bytes
	shortBits    = 14
)

// room is what the callers provide at least: MaxEncodedLen without the length in front.
func room(n int) int {
	switch {
	case n < 60:
		return n + 1
	case n < 1<<8:
		return n + 2
	case n < 1<<16:
		return n + 3
	case n < 1<<24:
		return n + 4
	}
	return n + 5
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

// vocabulary is what text consists of.
var vocabulary = sync.OnceValue(func() (words [6000][]byte) {
	const letters = "eeeeeeeeeeeetttttttttaaaaaaaaoooooooiiiiiiinnnnnnnsssssshhhhhhrrrrrrddddlllluuucccmmmwwwffggyyppbbvk"
	rng := check.NewRand(7)
	for i := range words {
		n := 1 + rng.IntN(4) + rng.IntN(4)
		if i > 200 {
			n += 1 + rng.IntN(5)
		}
		for ; n > 0; n-- {
			words[i] = append(words[i], letters[rng.IntN(len(letters))])
		}
	}
	return
})

// text returns n bytes that compress like English prose: words from a fixed vocabulary with Zipf frequencies.
func text(rng *rand.Rand, n int) []byte {
	words := vocabulary()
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

// numbers returns n bytes of records of 24 bytes with counters, small numbers and flags.
func numbers(rng *rand.Rand, n int) (out []byte) {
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

// mixed returns n bytes of pieces with different properties, and repetitions from all distances.
func mixed(rng *rand.Rand, n int) []byte {
	out := make([]byte, 0, n+64)
	for len(out) < n {
		size := 1 + rng.IntN(1+rng.IntN(1<<(3+rng.IntN(13))))
		size = min(size, n-len(out))
		switch rng.IntN(9) {
		case 0:
			out = append(out, text(rng, size)...)
		case 1:
			out = append(out, records(rng, size)...)
		case 2:
			size = min(size, 2000)
			for i := 0; i < size; i++ {
				out = append(out, byte(rng.Uint32()))
			}
		case 3:
			c := byte(rng.Uint32())
			for i := 0; i < size; i++ {
				out = append(out, c)
			}
		case 4:
			k := 2 + rng.IntN(4)
			for i := 0; i < min(size, 1000); i++ {
				out = append(out, 'a'+byte(rng.IntN(k)))
			}
		default:
			if len(out) == 0 {
				continue
			}
			offset := 1 + rng.IntN(len(out))
			if rng.IntN(3) > 0 {
				offset = 1 + rng.IntN(offset)>>rng.IntN(12)
			}
			size = min(size, 1<<(2+rng.IntN(9)))
			for i := 0; i < size; i++ {
				out = append(out, out[len(out)-offset])
			}
			if rng.IntN(2) == 0 {
				out = append(out, byte(rng.Uint32()))
			}
		}
	}
	return out[:n]
}

// A table entry holds bits of the product that is the hash next to the position. twins returns 8 bytes
// and others with the same entry in the same place that differ in the first 4 bytes.
func twins(rng *rand.Rand) (v, w uint64) {
	const low = prime & (1<<32 - 1)
	inverse := uint32(low)
	for range 4 {
		inverse *= 2 - inverse*low
	}
	place := func(v uint64) uint64 { return v << (64 - 8*hashBytes) * prime >> (64 - tableBits) }
	if rng.IntN(2) == 0 {
		place = func(v uint64) uint64 { return uint64(uint32(v) * shortPrime >> (32 - shortBits)) }
	}
	for {
		v = rng.Uint64()
		at := place(v)
		for range 2 << tableBits {
			w = rng.Uint64()
			w = w>>32<<32 | uint64((uint32(v)*low^uint32(w)>>(32-positionBits))*inverse)
			if place(w) == at && uint32(w) != uint32(v) {
				return v, w
			}
		}
	}
}

func appendRandom(rng *rand.Rand, out []byte, n int) []byte {
	for range n {
		out = append(out, byte(rng.Uint32()))
	}
	return out
}

func appendMatch(out []byte, offset, n int) []byte {
	for range n {
		out = append(out, out[len(out)-offset])
	}
	return out
}

// collide returns a short block in which a table entry looks like a match and is none, with and without a real match next to it.
func collide(rng *rand.Rand) []byte {
	v, w := twins(rng)
	b := appendRandom(rng, binary.LittleEndian.AppendUint64(nil, w), 4)
	out := binary.LittleEndian.AppendUint64(appendRandom(rng, nil, 1+rng.IntN(9)), v)
	out = appendRandom(rng, out, rng.IntN(9))
	switch k := rng.IntN(5); k {
	case 1, 2: // the real one starts 1 or 2 bytes later
		out = appendRandom(rng, append(out, b[k:]...), 3)
	case 3, 4: // or a byte earlier, and it is short
		x := byte(rng.Uint32())
		out = append(out, x)
		out = appendRandom(rng, append(out, b[:k]...), 3)
		out = append(out, x)
	}
	return appendRandom(rng, append(out, b...), 8+rng.IntN(60))
}

// codes returns a block with two matches of each length, the second one repeats the offset.
// The offset is distance, or up to 1000 bytes less than the length so far when that is more than 12000.
func codes(rng *rand.Rand, distance int, lengths ...int) []byte {
	out := appendRandom(rng, nil, min(distance, 12000))
	out = appendMatch(out, 100, distance-len(out))
	for _, n := range lengths {
		offset := distance
		if distance > 12000 {
			offset = max(offset, len(out)-rng.IntN(1000))
		}
		for range 2 {
			out = appendRandom(rng, appendMatch(out, offset, n), 5)
		}
	}
	return appendRandom(rng, out, 40)
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		tmp := new(table)
		check.Fill(rng, tmp[:]) // it is not empty when it comes from the pool
		one := func(group string, data []byte, k int) {
			src := check.Place[byte](k/2, len(data))
			copy(src, data)
			dst := check.Place[byte](k, room(len(src)))
			c := rec.Case(im.Name, group, src)
			got := im.Fn(dst, src, tmp)
			if got < 0 || got > len(dst) {
				t.Fatalf("%s %s n=%d: returned %d", im.Name, group, len(src), got)
			}
			if got > 0 {
				if back, ok := uns2(dst[:got]); !ok || !bytes.Equal(back, data) {
					t.Fatalf("%s %s n=%d: %d bytes that do not decode, %s", im.Name, group, len(src), got, check.Diff(back, data))
				}
			}
			c.Out(got, dst[:got])
		}
		for k := 0; k < 120; k++ {
			n := 8 + rng.IntN(1<<(10+k%7)-7)
			if k == 0 {
				n = limit - rng.IntN(20)
			}
			one("mixed", mixed(rng, n), k)
			if k%8 == 0 {
				one("text", text(rng, n), k)
				one("records", records(rng, n), k)
				one("numbers", numbers(rng, n), k)
			}
		}
		for n := 8; n < 100; n++ {
			one("short", mixed(rng, n), n)
			one("zeros", make([]byte, n), n)
			random := make([]byte, n)
			check.Fill(rng, random)
			one("random", random, n)
		}
		// codes for long literals and matches
		one("long", appendRandom(rng, appendMatch(appendRandom(rng, nil, 66000), 3, 5000), 40), 0)
		one("long", appendMatch(appendRandom(rng, appendMatch(appendRandom(rng, nil, 100), 50, 20), 66000), 50, 3000), 1)
		one("long", appendRandom(rng, make([]byte, 5000), 66000), 2)
		for k, data := range [][]byte{mixed(rng, limit), text(rng, limit), records(rng, limit), make([]byte, limit)} {
			one("limit", data, k)
		}
		for k := range 100 {
			one("collide", collide(rng), k)
		}
		for k := range 20 { // a match right behind another one, up to the end
			r := appendRandom(rng, nil, min(600, limit/3))
			out := append(appendRandom(rng, r, k%2), r[:20+rng.IntN(40)]...)
			one("tail", append(out, r[rng.IntN(len(r)/3):]...), k)
		}
		lengths := []int{4, 5, 11, 12, 64, 65, 66, 67, 68, 70, 263, 264, 272, 330, 5000}
		for k, offset := range []int{1, 2, 2047, 2048} {
			for _, n := range lengths {
				if offset+2*n+60 <= limit {
					one("codes", codes(rng, offset, n), k)
				}
			}
		}
		one("codes", codes(rng, 1, 66500), 0)
		one("codes", codes(rng, 2048, 65800), 1)
		one("codes", codes(rng, 65535, lengths...), 2)
		one("codes", codes(rng, 65536, lengths...), 3)
		one("codes", codes(rng, 70000, 66500), 4)
	})
}

// TestLarge needs more than 16 MB: the table has no room for bits of the product, and there are codes that only such inputs need.
func TestLarge(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(2)
		tmp := new(table)
		const size = 1 << 24
		const repeat = 16842751 // the longest repeat with one code
		random := make([]byte, size+100000)
		check.Fill(rng, random)
		period := appendMatch(appendRandom(rng, nil, 7), 7, 1200000)
		u := mixed(rng, 60000)
		join := func(s ...[]byte) []byte { return bytes.Join(s, nil) }
		for _, src := range [][]byte{
			join(make([]byte, repeat+4+9), text(rng, 3000)), // 4 bytes are left for the last code
			join(mixed(rng, 60000), bytes.Repeat(period[:7], size/7+10000)[:repeat+270], text(rng, 3000)),
			join(random, period),
			join(random, make([]byte, 1200000)),
			join(period, random),
			join(u, make([]byte, size-2*len(u)), u), // the longest input with bits of the product in the table
			join(u, make([]byte, size-2*len(u)+1), u),
		} {
			dst := check.Place[byte](0, room(len(src)))
			c := rec.Case(im.Name, "large", src)
			got := im.Fn(dst, src, tmp)
			if got == 0 {
				t.Fatalf("%s did not compress %d bytes", im.Name, len(src))
			}
			c.Out(got, dst[:got])
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	rng := check.NewRand(5)
	tmp := new(table)
	for _, size := range []int{1 << 16, 1 << 20} {
		const total = 1 << 18 // many blocks, so that the branches cannot be learned by heart
		random := make([]byte, max(total, size))
		check.Fill(rng, random)
		half := records(rng, len(random))
		for p := 0; p+1500 < len(half); p += 1000 + rng.IntN(3000) {
			copy(half[p:p+rng.IntN(1500)], random[p:])
		}
		for _, d := range []struct {
			name string
			data []byte
		}{
			{"text", text(rng, len(random))},
			{"records", records(rng, len(random))},
			{"table", numbers(rng, len(random))},
			{"mixed", half},
			{"random", random},
			{"zeros", make([]byte, len(random))},
		} {
			dst := make([]byte, room(size))
			n := len(d.data) / size
			check.Bench(b, impls, fmt.Sprint(d.name, " ", size), size, func(fn optFn, N int) {
				for i := 0; i < N; i++ {
					p := i % n * size
					fn(dst, d.data[p:p+size], tmp)
				}
			})
		}
	}
}
