//go:build arm64 || plan9_record

// Origin: the Go loop of the benchmark from intel/fastgo, compress/flate/inflate.go (BSD-3-Clause).

package flate

import (
	"bytes"
	stdflate "compress/flate"
	_ "embed"
	"encoding/binary"
	"math/bits"
	"math/rand/v2"
	"slices"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(state *inflate, output []byte, offset int) (written int, errno int)

// others are existing arm64 implementations.
var others []portFn

// portCode is a symbol of the literal/length table or of the distance table:
// extra bits are part of the code in the first and not in the second.
type portCode struct {
	code, n int // first bit lowest, length
	sym     int
}

var (
	portDistStart = [30]int{1, 2, 3, 4, 5, 7, 9, 13, 17, 25, 33, 49, 65, 97, 129, 193, 257, 385, 513, 769, 1025, 1537, 2049, 3073, 4097, 6145, 8193, 12289, 16385, 24577}
	portLenStart  = [29]int{3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 17, 19, 23, 27, 31, 35, 43, 51, 59, 67, 83, 99, 115, 131, 163, 195, 227, 258}
	portLenExtra  = [29]int{0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 1, 1, 2, 2, 2, 2, 3, 3, 3, 3, 4, 4, 4, 4, 5, 5, 5, 5, 0}
)

func portDistExtra(sym int) int { return max(0, sym/2-1) }

// canonical assigns the codes of RFC 1951 to code lengths.
func canonical(lens []int) []portCode {
	var codes []portCode
	next := 0
	for n := 1; n <= 15; n++ {
		for sym, l := range lens {
			if l == n {
				codes = append(codes, portCode{int(bits.Reverse16(uint16(next)) >> (16 - n)), n, sym})
				next++
			}
		}
		next <<= 1
	}
	return codes
}

// expand turns the 286 literal/length symbols into 254+length.
func expand(codes []portCode) []portCode {
	var out []portCode
	for _, c := range codes {
		if c.sym <= 256 {
			out = append(out, c)
			continue
		}
		if c.sym > 285 {
			continue
		}
		e := portLenExtra[c.sym-257]
		for x := 0; x < 1<<e; x++ {
			out = append(out, portCode{c.code | x<<c.n, c.n + e, 254 + portLenStart[c.sym-257] + x})
		}
	}
	return out
}

// groups calls f for each group of codes that share the first width bits.
func groups(codes []portCode, width int, f func(first, longest int, group []portCode)) {
	m := map[int][]portCode{}
	var order []int
	for _, c := range codes {
		if c.n > width {
			first := c.code & (1<<width - 1)
			if m[first] == nil {
				order = append(order, first)
			}
			m[first] = append(m[first], c)
		}
	}
	for _, first := range order {
		longest := 0
		for _, c := range m[first] {
			longest = max(longest, c.n)
		}
		f(first, longest, m[first])
	}
}

// setLitLen fills the literal/length table; up to most symbols share an entry.
func (s *inflate) setLitLen(codes []portCode, most int) {
	t := &s.litLenTable
	*t = largeHuffCodeTable{}
	var single [1 << 12]portCode
	for _, c := range codes {
		for x := c.code; c.n <= 12 && x < 1<<12; x += 1 << c.n {
			single[x] = c
		}
	}
	for x := range single {
		var syms, n, count int
		for count < most {
			c := single[x>>n]
			if c.n == 0 || n+c.n > 12 || count == 2 && c.sym == 512 { // which would set bit 25
				break
			}
			syms |= c.sym << (8 * count)
			n += c.n
			count++
			if c.sym >= 256 {
				break
			}
		}
		if count > 0 {
			t.shortCodeLookup[x] = uint32(syms | count<<26 | n<<28)
		}
	}
	at := 0
	groups(codes, 12, func(first, longest int, group []portCode) {
		t.shortCodeLookup[first] = uint32(at | 1<<25 | longest<<26)
		for _, c := range group {
			for x := c.code >> 12; x < 1<<(longest-12); x += 1 << (c.n - 12) {
				t.longCodeLookup[at+x] = uint16(c.sym | c.n<<10)
			}
		}
		at += 1 << (longest - 12)
	})
}

func (s *inflate) setDist(codes []portCode) {
	t := &s.distTable
	*t = smallHuffCodeTable{}
	entry := func(c portCode, shift int) uint16 {
		if c.sym >= 30 {
			return uint16(c.n)
		}
		return uint16(c.sym | portDistExtra(c.sym)<<5 | c.n<<shift)
	}
	for _, c := range codes {
		for x := c.code; c.n <= 10 && x < 1<<10; x += 1 << c.n {
			t.ShortCodeLookup[x] = entry(c, 11)
		}
	}
	at := 0
	groups(codes, 10, func(first, longest int, group []portCode) {
		t.ShortCodeLookup[first] = uint16(at | 1<<10 | longest<<11)
		for _, c := range group {
			for x := c.code >> 10; x < 1<<(longest-10); x += 1 << (c.n - 10) {
				t.LongCodeLookup[at+x] = entry(c, 10)
			}
		}
		at += 1 << (longest - 10)
	})
}

// portStream is a block in the making.
type portStream struct {
	lit, dist []portCode
	most      int // symbols per table entry
	pad       int // unused bits in front
	out       []byte
	nbits     int
}

func (s *portStream) add(v, n int) {
	for ; n > 0; n-- {
		if s.nbits%8 == 0 {
			s.out = append(s.out, 0)
		}
		s.out[s.nbits/8] |= byte(v&1) << (s.nbits % 8)
		s.nbits++
		v >>= 1
	}
}

func (s *portStream) code(codes []portCode, sym int) bool {
	for _, c := range codes {
		if c.sym == sym {
			s.add(c.code, c.n)
			return true
		}
	}
	return false
}

// portBits reads the bits of the state and then those of the input.
type portBits struct {
	first uint64
	n     int
	in    []byte
	pos   int
}

func (b *portBits) peek(n int) int {
	v := 0
	for i := 0; i < n; i++ {
		p := b.pos + i
		bit := 0
		if p < b.n {
			bit = int(b.first >> p & 1)
		} else if p -= b.n; p < 8*len(b.in) {
			bit = int(b.in[p/8] >> (p % 8) & 1)
		}
		v |= bit << i
	}
	return v
}

func find(codes []portCode, v int) (portCode, bool) {
	for _, c := range codes {
		if v&(1<<c.n-1) == c.code {
			return c, true
		}
	}
	return portCode{}, false
}

type portResult struct {
	written, errno int
	sure           int // bytes of the output that are defined
	loaded         int // bytes taken from the input
	bitsLen        int
	bits           uint64 // the lowest bitsLen
	overflowClear  bool
}

// refDecode decodes with the codes, one bit after the other. It checks the limits
// where the original does: before each table entry. The entries of 12 bits have up to most symbols.
func refDecode(lit, dist []portCode, most int, st *inflate, out []byte, limit, offset int) (r portResult) {
	b := portBits{st.bits, int(st.bitsLen), st.input, 0}
	loaded := 0
	refill := func() { loaded += (64 - (b.n + 8*loaded - b.pos)) / 8 }
	at := offset
	stop := func(errno int) portResult {
		r.written, r.errno, r.loaded = at, errno, loaded
		r.bitsLen = b.n + 8*loaded - b.pos
		r.overflowClear = errno == 1
		r.bits = uint64(b.peek(r.bitsLen))
		if r.sure < 0 {
			r.sure = at
		}
		return r
	}
	r.sure = -1
	refill()
	if loaded > len(st.input)-8 {
		loaded = 0
		return stop(1)
	}
	for second := false; ; second = !second {
		if loaded > len(st.input)-8 {
			return stop(1)
		}
		if at > limit {
			return stop(2)
		}
		// one table entry
		var last portCode
		n := 0
		for count := 0; count < most; count++ {
			c, ok := find(lit, b.peek(n+20)>>n)
			if !ok || count > 0 && (n+c.n > 12 || count == 2 && c.sym == 512) {
				if count == 0 {
					return stop(-2)
				}
				break
			}
			n += c.n
			last = c
			out[at] = byte(c.sym) // of an end or a length, too
			at++
			if c.sym >= 256 || c.n > 12 {
				break
			}
		}
		b.pos += n
		if !second {
			refill()
		}
		if last.sym < 256 {
			continue
		}
		if last.sym == 256 {
			at--
			return stop(0)
		}
		if second {
			refill()
		}
		second = true // the next entry is the first of an iteration
		c, ok := find(dist, b.peek(15))
		if !ok || c.sym >= 30 {
			// The original gives up if the bits that are left are not enough, which never happens.
			r.sure = at - 1
			return stop(-2)
		}
		b.pos += c.n
		e := portDistExtra(c.sym)
		d := portDistStart[c.sym] + b.peek(e)
		b.pos += e
		at--
		r.sure = at
		length := last.sym - 254
		if at-d < 0 {
			at += length
			return stop(-1 - d)
		}
		r.sure = -1
		for ; length > 0; length-- {
			out[at] = out[at-d]
			at++
		}
	}
}

// portRun compares one call with the reference. The output has limit bytes and the slop behind them.
func portRun(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, k int, s *portStream, st *inflate, limit, offset int) portResult {
	out := golden.Place[byte](k, limit+outBufferSlop)
	want := append([]byte(nil), out...)
	want = append(want, make([]byte, 300)...)
	r := refDecode(s.lit, s.dist, s.most, st, want, limit, offset)
	in := st.input
	st.writeOverflowLits, st.writeOverflowLen, st.copyOverflowLength, st.copyOverflowDistance = 11, 12, 13, 14
	table := unsafe.Slice((*byte)(unsafe.Pointer(&st.litLenTable)), unsafe.Sizeof(st.litLenTable)+unsafe.Sizeof(st.distTable))
	keep := append([]byte(nil), table...)
	c := rec.Case(im.Name, group, in, st.bits, st.bitsLen, table, out[:offset], limit)
	written, errno := im.Fn(st, out[:limit], offset)
	if written != r.written || errno != r.errno {
		t.Fatalf("%s %s %d: written %d errno %d, want %d and %d", im.Name, group, k, written, errno, r.written, r.errno)
	}
	if d := golden.Diff(out[:r.sure], want[:r.sure]); d != "" {
		t.Fatalf("%s %s %d: output %s", im.Name, group, k, d)
	}
	if len(st.input) != len(in)-r.loaded || cap(st.input) != cap(in)-r.loaded || unsafe.SliceData(st.input) != unsafe.SliceData(in[r.loaded:]) || int(st.bitsLen) != r.bitsLen {
		t.Fatalf("%s %s %d: %d bytes and %d bits left, want %d and %d", im.Name, group, k, len(st.input), st.bitsLen, len(in)-r.loaded, r.bitsLen)
	}
	mask := ^uint64(0) >> (64 - r.bitsLen)
	if st.bits&mask != r.bits {
		t.Fatalf("%s %s %d: bits %#x, want %#x", im.Name, group, k, st.bits&mask, r.bits)
	}
	// Bits above bitsLen must be those that follow.
	next := binary.LittleEndian.Uint64(append(append([]byte(nil), st.input...), 0, 0, 0, 0, 0, 0, 0, 0)) << (r.bitsLen & 63)
	if r.bitsLen < 64 && st.bits&^mask&^next != 0 {
		t.Fatalf("%s %s %d: wrong bits %#x above %d", im.Name, group, k, st.bits, r.bitsLen)
	}
	lits, n := int32(11), int32(12)
	if r.overflowClear {
		lits, n = 0, 0
	}
	if st.writeOverflowLits != lits || st.writeOverflowLen != n || st.copyOverflowLength != 0 || st.copyOverflowDistance != 0 {
		t.Fatalf("%s %s %d: overflow fields %d %d %d %d", im.Name, group, k, st.writeOverflowLits, st.writeOverflowLen, st.copyOverflowLength, st.copyOverflowDistance)
	}
	if !bytes.Equal(keep, table) {
		t.Fatalf("%s %s %d: table changed", im.Name, group, k)
	}
	c.Out(written, errno, out[:r.sure], len(st.input), st.bits&mask, st.bitsLen)
	return r
}

// randomLens splits leaves until the code has n symbols, long ones preferred if deep.
func randomLens(rng *rand.Rand, n, size int, deep bool) []int {
	lens := []int{1, 1}
	for len(lens) < n {
		i := rng.IntN(len(lens))
		if deep && rng.IntN(3) > 0 {
			i = len(lens) - 1
		}
		for lens[i] == 15 {
			i = rng.IntN(len(lens))
		}
		lens[i]++
		lens = append(lens, lens[i])
	}
	out := make([]int, size)
	for i, p := range rng.Perm(size)[:n] {
		out[p] = lens[i]
	}
	return out
}

// randomStream has nsym symbols with the given share of matches (percent).
func randomStream(rng *rand.Rand, kind, nsym, offset int) *portStream {
	s := &portStream{most: 1 + kind%3}
	ll := randomLens(rng, []int{20, 286, 120, 60}[kind%4], 286, kind%5 < 2)
	for _, sym := range []int{256, 285, 257 + rng.IntN(8), rng.IntN(256)} { // symbols that must not be missing
		if ll[sym] == 0 {
			i := rng.IntN(286)
			for ll[i] == 0 || i == 256 || i == 285 {
				i = rng.IntN(286)
			}
			ll[sym], ll[i] = ll[i], 0
		}
	}
	s.lit = expand(canonical(ll))
	s.dist = canonical(randomLens(rng, []int{30, 32, 12, 2}[kind/2%4], 32, kind%7 < 4))
	var lits, lens []portCode
	for _, c := range s.lit {
		if c.sym < 256 {
			lits = append(lits, c)
		} else if c.sym > 256 {
			lens = append(lens, c)
		}
	}
	s.pad = rng.IntN(8)
	s.add(0, s.pad)
	at := offset
	matches := []int{30, 5, 90, 60}[kind/3%4]
	for i := 0; i < nsym; i++ {
		if at > 0 && len(lens) > 0 && rng.IntN(100) < matches || len(lits) == 0 {
			var near []portCode
			for _, c := range s.dist {
				if c.sym < 30 && portDistStart[c.sym]+1<<portDistExtra(c.sym)-1 <= at {
					near = append(near, c)
				}
			}
			if len(near) > 0 {
				c := lens[rng.IntN(len(lens))]
				if i%4 == 0 {
					c = lens[rng.IntN(1+len(lens)/8)]
				}
				s.add(c.code, c.n)
				at += c.sym - 254
				c = near[rng.IntN(len(near))]
				s.add(c.code, c.n)
				s.add(rng.IntN(1<<portDistExtra(c.sym)), portDistExtra(c.sym))
				continue
			}
		}
		if len(lits) > 0 {
			c := lits[rng.IntN(len(lits))]
			s.add(c.code, c.n)
			at++
		}
	}
	return s
}

// state puts the stream into guarded memory; the first bytes are in the bits of the state already.
func (s *portStream) state(k, bytes int) *inflate {
	st := golden.New[inflate](k)
	st.setLitLen(s.lit, s.most)
	st.setDist(s.dist)
	st.start(s.out, k, s.pad, bytes)
	return st
}

func (st *inflate) start(stream []byte, k, pad, bytes int) {
	st.bits = 0
	for i, b := range stream[:bytes] {
		st.bits |= uint64(b) << (8 * i)
	}
	st.bits >>= pad
	st.bitsLen = int32(max(0, 8*bytes-pad))
	in := golden.Place[byte](k, len(stream)-bytes)
	copy(in, stream[bytes:])
	st.input = in
}

// portText is text of words with a skewed distribution.
func portText(rng *rand.Rand, n int) []byte {
	words := make([][]byte, 3000)
	for i := range words {
		w := make([]byte, 2+rng.IntN(5)+rng.IntN(5))
		for j := range w {
			w[j] = "eeeeettttaaaooiinnsshhrrddlcumwfgypbvk"[rng.IntN(38)]
		}
		words[i] = w
	}
	var out []byte
	for len(out) < n {
		x := rng.Float64()
		out = append(out, words[int(x*x*x*float64(len(words)))]...)
		out = append(out, "      ,.\n"[rng.IntN(9)])
		if out[len(out)-1] == ',' {
			out = append(out, ' ')
		}
	}
	return out[:n]
}

// portRecords are records with counters and few different values.
func portRecords(rng *rand.Rand, n int) []byte {
	var out []byte
	for i := uint32(rng.IntN(1 << 20)); len(out) < n; i++ {
		out = binary.LittleEndian.AppendUint32(out, i)
		out = binary.LittleEndian.AppendUint32(out, uint32(rng.IntN(40))*1000)
		out = append(out, "status=active;region=north;"[:13+14*rng.IntN(2)]...)
		out = append(out, byte(rng.IntN(256)), 0, 0, 0)
	}
	return out[:n]
}

// portSkewed are bytes without matches.
func portSkewed(rng *rand.Rand, n int) []byte {
	out := make([]byte, n)
	for i := range out {
		x := rng.Float64()
		out[i] = byte(x * x * 200)
	}
	return out
}

// stdBlock compresses with the standard library and reads the header of the
// first block. The result is nil if that has no codes.
func stdBlock(tb testing.TB, plain []byte, level int) *portStream {
	var buf bytes.Buffer
	w, err := stdflate.NewWriter(&buf, level)
	if err != nil {
		tb.Fatal(err)
	}
	w.Write(plain)
	w.Close()
	b := portBits{in: buf.Bytes()}
	get := func(n int) int {
		v := b.peek(n)
		b.pos += n
		return v
	}
	get(1)
	var ll, dd []int
	switch get(2) {
	case 1:
		for i := range 288 {
			ll = append(ll, []int{8, 9, 7, 8}[min(i/144, 1)+min(i/256, 1)+min(i/280, 1)])
		}
		dd = slices.Repeat([]int{5}, 32)
	case 2:
		hlit, hdist, hclen := get(5)+257, get(5)+1, get(4)+4
		var cl [19]int
		for i := range hclen {
			cl[[]int{16, 17, 18, 0, 8, 7, 9, 6, 10, 5, 11, 4, 12, 3, 13, 2, 14, 1, 15}[i]] = get(3)
		}
		codes := canonical(cl[:])
		var lens []int
		for len(lens) < hlit+hdist {
			c, ok := find(codes, b.peek(7))
			if !ok {
				tb.Fatal("bad header")
			}
			b.pos += c.n
			switch c.sym {
			case 16:
				lens = append(lens, slices.Repeat(lens[len(lens)-1:], 3+get(2))...)
			case 17:
				lens = append(lens, make([]int, 3+get(3))...)
			case 18:
				lens = append(lens, make([]int, 11+get(7))...)
			default:
				lens = append(lens, c.sym)
			}
		}
		ll, dd = lens[:hlit], lens[hlit:]
	default: // a stored block
		return nil
	}
	return &portStream{lit: expand(canonical(ll)), dist: canonical(dd), most: 3, pad: b.pos % 8, out: buf.Bytes()[b.pos/8:]}
}

// The original has made these tables, too.
var (
	//go:embed testdata/mixed6000_state.bin
	portState []byte
	//go:embed testdata/mixed6000_input.bin
	portInput []byte
	//go:embed testdata/mixed6000_plain.bin
	portPlain []byte
)

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for i := 0; i < 400; i++ {
			offset := []int{0, 1, 5, 40, 300, 1500}[rng.IntN(6)]
			if i%50 == 24 {
				offset = 32768 + rng.IntN(100) // every distance is valid
			}
			s := randomStream(rng, i, 5+rng.IntN(60), offset)
			group := "end"
			switch i % 4 {
			case 0, 1:
				s.code(s.lit, 256)
				for j := 0; j < 3; j++ {
					s.add(rng.IntN(1<<30), 30)
				}
			case 2:
				group = "input"
			case 3: // whatever comes
				group = "random"
				for range rng.IntN(1 + len(s.lit)/8) { // no longer valid
					j := rng.IntN(len(s.lit))
					s.lit = slices.Delete(s.lit, j, j+1)
				}
				for j := 0; j < 8; j++ {
					s.add(rng.IntN(1<<30), 30)
				}
			}
			// The caller guarantees more than 24 bytes. With less than what the first
			// load takes and eight more, the original decodes bits that it does not have.
			have := rng.IntN(9)
			first := max(0, 8*have-s.pad)
			if have == 0 {
				s.out, s.pad = append([]byte{0}, s.out...), 0 // new first symbols
			}
			for len(s.out) < have+8+(64-first)/8 {
				s.add(rng.IntN(256), 8)
			}
			st := s.state(i, have)
			limit := offset + 20000
			if i%8 < 3 {
				limit = offset + rng.IntN(600)
				group = "output"
			}
			portRun(t, rec, im, group, i, s, st, limit, offset)
		}

		// all short distances with many lengths
		ll := make([]int, 286)
		for i := range ll {
			ll[i] = 9
		}
		for i := 256; i < 286; i++ {
			ll[i] = 6
		}
		dd := slices.Repeat([]int{5}, 32)
		for part := 0; part < 4; part++ {
			s := &portStream{lit: expand(canonical(ll)), dist: canonical(dd), most: 3}
			at := 0
			for ; at < 50; at++ {
				s.code(s.lit, rng.IntN(256))
			}
			for d := 1 + part; d <= 48; d += 4 {
				for n := 3; n <= 258; n += 1 + n/20*rng.IntN(4) {
					for range rng.IntN(3) {
						s.code(s.lit, rng.IntN(256))
					}
					s.code(s.lit, 254+n)
					sym := 0
					for sym < 29 && portDistStart[sym+1] <= d {
						sym++
					}
					s.code(s.dist, sym)
					s.add(d-portDistStart[sym], portDistExtra(sym))
				}
			}
			s.code(s.lit, 256)
			s.out = append(s.out, make([]byte, 24)...)
			if r := portRun(t, rec, im, "copies", part, s, s.state(part, 1), 150000, 0); r.errno != 0 {
				t.Fatal("copies: errno", r.errno)
			}
		}

		for i, plain := range [][]byte{portText(rng, 3000), portRecords(rng, 3000), portSkewed(rng, 1500), portText(rng, 90)} {
			for _, level := range []int{1, 6, -2} {
				s := stdBlock(t, plain, level)
				if s == nil {
					continue
				}
				s.out = append(s.out, make([]byte, 24)...)
				st := s.state(i, 1+rng.IntN(3))
				r := portRun(t, rec, im, "std", i, s, st, len(plain), 0)
				if r.errno != 0 || r.written != len(plain) {
					t.Fatalf("std %d level %d: written %d errno %d", i, level, r.written, r.errno)
				}
			}
		}

		st := golden.New[inflate](0)
		copy(unsafe.Slice((*byte)(unsafe.Pointer(st)), len(portState)), portState)
		st.input = golden.Place[byte](0, len(portInput)+24)
		copy(st.input, portInput)
		out := golden.Place[byte](0, len(portPlain)+outBufferSlop)
		written, errno := im.Fn(st, out[:len(portPlain)], 0)
		if errno != 0 || !bytes.Equal(out[:written], portPlain) {
			t.Fatalf("%s: tables of the original: written %d errno %d", im.Name, written, errno)
		}
	})
}

// goDecode is decodeHuffmanLargeLoop of intel/fastgo with the limits of the assembly.
// Copyright (c) 2024, Intel Corporation. SPDX-License-Identifier: BSD-3-Clause
func goDecode(st *inflate, out []byte, at int) (int, int) {
	bits, n, in := st.bits, uint(st.bitsLen), st.input
	errno := 0
	lit, dist := &st.litLenTable, &st.distTable
	for {
		if len(in) < 8 {
			errno = 1
			break
		}
		if n < 48 {
			bits |= binary.LittleEndian.Uint64(in) << (n & 63)
			k := (63 - n) / 8
			in = in[k:]
			n += 8 * k
		}
		e := lit.shortCodeLookup[bits&(1<<12-1)]
		if e&(1<<25) == 0 {
			k := uint(e >> 28)
			if k == 0 {
				errno = -2
				break
			}
			bits >>= k & 63
			n -= k
			count := int(e >> 26 & 3)
			e &= 1<<25 - 1
			if at+8 > len(out) {
				errno = 2
				break
			}
			binary.LittleEndian.PutUint32(out[at:], e)
			at += count
			e >>= 8 * uint(count-1) & 31
		} else {
			x := uint32(bits) & (1<<(e>>26&31) - 1)
			e = uint32(lit.longCodeLookup[(e&(1<<25-1)+x>>12)%1264])
			k := uint(e >> 10)
			if k == 0 {
				errno = -2
				break
			}
			bits >>= k & 63
			n -= k
			e &= 1023
			if at >= len(out) {
				errno = 2
				break
			}
			out[at] = byte(e)
			at++
		}
		if e < 256 {
			continue
		}
		at--
		if e == 256 {
			break
		}
		if len(in) < 8 {
			errno = 1
			break
		}
		if n < 48 {
			bits |= binary.LittleEndian.Uint64(in) << (n & 63)
			k := (63 - n) / 8
			in = in[k:]
			n += 8 * k
		}
		length := int(e) - 254
		d := uint32(dist.ShortCodeLookup[bits&(1<<10-1)])
		k := uint(d >> 11)
		if d&(1<<10) != 0 {
			x := uint32(bits) & (1<<(d>>11) - 1)
			d = uint32(dist.LongCodeLookup[(d&511+x>>10)%80])
			k = uint(d >> 10)
		}
		if k == 0 {
			errno = -2
			break
		}
		bits >>= k & 63
		n -= k
		extra := uint(d >> 5 & 15)
		back := portDistStart[min(d&31, 29)] + int(bits&(1<<extra-1))
		bits >>= extra
		n -= extra
		if back > at {
			errno = -1 - back
			break
		}
		if at+length > len(out) {
			errno = 2
			break
		}
		if back >= length {
			copy(out[at:at+length], out[at-back:])
			at += length
		} else {
			for end := at + length; at < end; {
				at += copy(out[at:end], out[end-length-back:at])
			}
		}
	}
	st.bits, st.bitsLen, st.input = bits, int32(n), in
	return at, errno
}

func BenchmarkPort(b *testing.B) {
	for _, c := range []struct {
		label string
		plain func(rng *rand.Rand, n int) []byte
		n     int
		level int
	}{
		{"text1K", portText, 1 << 10, 6},
		{"text32K", portText, 1 << 15, 6},
		{"records32K", portRecords, 1 << 15, 6},
		{"literals32K", portSkewed, 1 << 15, -2},
	} {
		jobs := 1 << 17 / c.n
		rng := golden.NewRand(2)
		states := make([]*inflate, min(jobs, 32))
		bytesOut := 0
		out := make([]byte, c.n+outBufferSlop)
		for i := range states {
			plain := c.plain(rng, c.n)
			s := stdBlock(b, plain, c.level)
			st := new(inflate)
			st.setLitLen(s.lit, 3)
			st.setDist(s.dist)
			st.start(append(s.out, make([]byte, 32)...), 0, s.pad, 1)
			st.input = append([]byte(nil), st.input...)
			states[i] = st
			save := *st
			n, errno := goDecode(st, out, 0)
			*st = save
			if errno != 0 || !bytes.Equal(out[:n], plain[:n]) {
				b.Fatal("wrong test data ", errno)
			}
			bytesOut += n
		}
		run := func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				st := states[i%len(states)]
				in, v, n := st.input, st.bits, st.bitsLen
				fn(st, out[:c.n], 0)
				st.input, st.bits, st.bitsLen = in, v, n
			}
		}
		golden.Bench(b, impls, c.label, bytesOut/len(states), run)
		golden.Ref(b, "go", c.label, bytesOut/len(states), func(N int) {
			for i := 0; i < N; i++ {
				st := states[i%len(states)]
				in, v, n := st.input, st.bits, st.bitsLen
				goDecode(st, out, 0)
				st.input, st.bits, st.bitsLen = in, v, n
			}
		})
		for _, fn := range others {
			golden.Ref(b, "asm:fastgo", c.label, bytesOut/len(states), func(N int) { run(fn, N) })
		}
	}
}
