//go:build arm64 || plan9_record

// Origin: the Go loop of the benchmark from klauspost/compress, huff0/decompress.go (BSD-3-Clause).

package huff0

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/bits"
	"math/rand/v2"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(ctx *decompress4xContext)

const (
	portMaxLog = 11 // longest code
	portStep   = 2  // symbols per stream and iteration
)

// portCode is a prefix code in the form of the huff0 single-symbol table.
type portCode struct {
	log   int
	tbl   []dEntrySingle
	sym   []byte
	code  []uint16
	width []int
}

// newPortCode builds a complete code with n symbols and at most log bits by
// splitting random leaves. skew prefers the newest leaf, which gives long codes.
func newPortCode(rng *rand.Rand, k, log, n int, skew bool) *portCode {
	c := &portCode{log: log, width: []int{0}}
	for len(c.width) < n || c.width[len(c.width)-1] == 0 {
		i := rng.IntN(len(c.width))
		if skew && rng.IntN(4) != 0 {
			i = len(c.width) - 1
		}
		if c.width[i] == log {
			if !skew {
				continue
			}
			i = 0
			for c.width[i] == log {
				i++
			}
		}
		c.width[i]++
		c.width = append(c.width, c.width[i])
	}
	// huff0 puts the longest codes first
	for i := range c.width {
		for j := i; j > 0 && c.width[j] > c.width[j-1]; j-- {
			c.width[j], c.width[j-1] = c.width[j-1], c.width[j]
		}
	}
	perm := rng.Perm(256)
	c.tbl = golden.Place[dEntrySingle](k, 1<<log)
	at := 0
	for i, w := range c.width {
		c.sym = append(c.sym, byte(perm[i]))
		c.code = append(c.code, uint16(at>>(log-w)))
		for j := 0; j < 1<<(log-w); j++ {
			c.tbl[at] = dEntrySingle{entry: uint16(perm[i])<<8 | uint16(w)}
			at++
		}
	}
	return c
}

// encode writes n random symbols as huff0 does: backwards, a marker bit on top.
// Few wide codes are drawn if flat is false.
func (c *portCode) encode(rng *rand.Rand, k, n int, flat bool) (in, plain []byte) {
	var ids []int
	bitsTotal := 1
	for i := 0; i < n; i++ {
		id := rng.IntN(len(c.sym))
		if !flat {
			t := rng.IntN(1 << c.log) // as frequent as the code is short
			for id = 0; t >= 1<<(c.log-c.width[id]); id++ {
				t -= 1 << (c.log - c.width[id])
			}
		}
		ids = append(ids, id)
		bitsTotal += c.width[id]
		plain = append(plain, c.sym[id])
	}
	in = golden.Place[byte](k, (bitsTotal+7)/8)
	clear(in)
	at := bitsTotal - 1
	in[at/8] |= 1 << (at % 8)
	for _, id := range ids {
		for b := c.width[id] - 1; b >= 0; b-- {
			at--
			in[at/8] |= byte(c.code[id]>>b&1) << (at % 8)
		}
	}
	return in, plain
}

// start is bitReaderShifted.init for inputs of at least eight bytes.
func (b *bitReaderShifted) start(in []byte) {
	last := in[len(in)-1]
	b.in = in
	b.off = uint(len(in) - 8)
	b.bitsRead = uint8(9 - bits.Len8(last))
	b.value = binary.LittleEndian.Uint64(in[b.off:]) << b.bitsRead
}

// refill32 takes the next four bytes if more than used bits are used up.
func (b *bitReaderShifted) refill32(used uint8) bool {
	if b.bitsRead <= used {
		return false
	}
	b.off -= 4
	b.bitsRead -= 32
	b.value |= uint64(binary.LittleEndian.Uint32(b.in[b.off:])) << b.bitsRead
	return true
}

func (b *bitReaderShifted) symbol(tbl []dEntrySingle, peek uint8) byte {
	v := tbl[b.value>>(peek&63)].entry
	b.bitsRead += uint8(v)
	b.value <<= uint8(v) & 63
	return byte(v >> 8)
}

// use decodes up to n symbols, but does not refill afterwards: up to 64 bits are used.
func (b *bitReaderShifted) use(c *portCode, n int) {
	b.refill32(31)
	for ; n > 0 && int(b.bitsRead)+c.log <= 64; n-- {
		b.symbol(c.tbl, uint8(64-c.log))
	}
}

// skewed gives a reader that would match the input if 16*k bits were used, but other bits are.
func (b *bitReaderShifted) skewed(k int) {
	b.value = binary.LittleEndian.Uint64(b.in[b.off:]) << (16 * k)
	b.bitsRead = uint8(16 * (k ^ 1))
}

// randomReader has a state that no real stream leads to.
func randomReader(rng *rand.Rand, k, n, minOff int) bitReaderShifted {
	in := golden.Place[byte](k, n)
	golden.Fill(rng, in)
	return bitReaderShifted{in: in, off: uint(minOff + rng.IntN(n-minOff+1)), value: rng.Uint64(), bitsRead: uint8(rng.IntN(54))}
}

// ref4x is the loop as klauspost/compress describes it, on slices: all four
// streams are decoded for one more iteration after the output reaches limit;
// a stream that gets below four unread bytes ends the loop as well.
func ref4x(br *[4]bitReaderShifted, peek uint8, out []byte, every int, tbl []dEntrySingle, limit int) int {
	at := 0
	for last := false; !last; at += portStep {
		last = at >= limit
		for s := range br {
			if br[s].refill32(32) && br[s].off < 4 {
				last = true
			}
			for k := 0; k < portStep; k++ {
				out[s*every+at+k] = br[s].symbol(tbl, peek)
			}
		}
	}
	return at * 4
}

type portJob struct {
	br    [4]bitReaderShifted
	code  *portCode
	every int
	limit int
	size  int // bytes of the output buffer
}

func (j *portJob) run(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, k int) {
	peek := uint8(64 - j.code.log)
	want := golden.Buf[byte](j.size)
	out := golden.Place[byte](k, j.size)
	copy(want, out)
	ref := j.br
	decoded := ref4x(&ref, peek, want, j.every, j.code.tbl, j.limit)
	br := golden.New[[4]bitReaderShifted](k)
	*br = j.br
	ctx := golden.New[decompress4xContext](k + 1)
	*ctx = decompress4xContext{pbr: br, peekBits: peek, out: &out[0], dstEvery: j.every, tbl: &j.code.tbl[0], decoded: -5, limit: &out[j.limit]}
	keep := *ctx
	state := func(b *[4]bitReaderShifted) (s [12]uint64) {
		for i := range b {
			s[3*i], s[3*i+1], s[3*i+2] = uint64(b[i].off), b[i].value, uint64(b[i].bitsRead)
		}
		return s
	}
	var c *golden.Case
	if rec != nil {
		c = rec.Case(im.Name, group, j.code.tbl, j.br[0].in, j.br[1].in, j.br[2].in, j.br[3].in, state(&j.br), j.every, j.limit, peek)
	}
	im.Fn(ctx)
	if ctx.decoded != decoded {
		t.Fatalf("%s %s: decoded %d, want %d", im.Name, group, ctx.decoded, decoded)
	}
	if d := golden.Diff(out, want); d != "" {
		t.Fatalf("%s %s: output %s", im.Name, group, d)
	}
	if got, want := state(br), state(&ref); got != want {
		t.Fatalf("%s %s: readers %x want %x", im.Name, group, got, want)
	}
	keep.decoded = decoded
	if *ctx != keep {
		t.Fatalf("%s %s: context changed", im.Name, group)
	}
	if c != nil {
		c.Out(ctx.decoded, out, state(br))
	}
}

// portStreams compresses n or more random symbols: every stream has at least
// twelve bytes, because the readers must start with off >= 4.
func portStreams(rng *rand.Rand, k, log, syms, n int, skew bool) (j portJob, plain []byte) {
again:
	plain = plain[:0]
	j.code = newPortCode(rng, k, log, syms, skew)
	j.every = (n + 3) / 4
	for s := range j.br {
		in, p := j.code.encode(rng, k+s, min(j.every, n-s*j.every), skew && s == k%4)
		plain = append(plain, p...)
		if len(in) < 12 {
			n += n / 2
			goto again
		}
		j.br[s].start(in)
	}
	j.limit = j.every - 4
	j.size = n + 8
	return j, plain
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		// Real streams with every kind of code, from a few to a few hundred symbols each.
		for i := 0; i < 160; i++ {
			log := 2 + i%(portMaxLog-1)
			syms := 2 + rng.IntN(min(255, 1<<log-1))
			j, _ := portStreams(rng, i, log, syms, 48+4*i+rng.IntN(100), i%3 == 0)
			j.run(t, rec, im, fmt.Sprint("stream", log), i)
		}
		for i := 0; i < 24; i++ { // long enough for every variant of the loop
			log := portMaxLog - i%3*i%(portMaxLog-3)
			j, _ := portStreams(rng, i, log, 2+rng.IntN(min(255, 1<<log-1)), 2000*(1+i%3)+rng.IntN(100), i%3 == 0)
			if i%4 == 3 {
				j.limit = rng.IntN(j.limit >> (i % 8))
			}
			j.run(t, rec, im, "long", i)
		}
		// One stream ends long before the others: corrupt data, but the loops must not read on.
		// Without a long stream all four are short.
		for i := 0; i < 240; i++ {
			log := []int{portMaxLog, 3, portMaxLog - 2}[i/4%3]
			long := []int{120, 700, 3800}[i/12%3]
			j, _ := portStreams(rng, i, log, min(60, 1<<log), long, false)
			for s := range j.br {
				if s != i%4 && long > 120 {
					continue
				}
				in, _ := j.code.encode(rng, i/4+s, 100*rng.IntN(24)/log/8+100/log, i%8 < 4)
				if len(in) >= 12 {
					j.br[s].start(in)
				}
				if i%3 == 0 && j.br[s].off >= 8 {
					j.br[s].use(j.code, rng.IntN(20))
				}
			}
			if s := i % 4; i%12 >= 8 && long == 3800 { // shorter, but long enough for the wide table
				j, _ = portStreams(rng, i, portMaxLog, 60, long, false)
				in, _ := j.code.encode(rng, i/4, 750+rng.IntN(60), false)
				j.br[s].start(in)
			}
			j.limit = j.every
			j.run(t, rec, im, "uneven", i)
		}
		// The same with the wide table, which only the length of the last stream decides.
		for i := 0; i < 90; i++ {
			j, _ := portStreams(rng, i, portMaxLog, 60, 3800, false)
			in := j.br[i%3].in
			j.br[i%3].start(in[len(in)-18-i/3%10:]) // one or two passes of the fast loop, or none
			j.run(t, rec, im, "uneven", i)
		}
		// The output limit stops the loop: every value of limit modulo the step, also none left.
		for i := 0; i < 120; i++ {
			log := []int{portMaxLog, portMaxLog - 1, 3}[i%3]
			j, _ := portStreams(rng, i, log, min(60, 1<<log), 1600, false)
			j.limit = i
			j.run(t, rec, im, "limit", i)
			j.limit = rng.IntN(130)
			// Later in the stream, with up to 64 bits used.
			for s := range j.br {
				j.br[s].use(j.code, rng.IntN(12))
			}
			j.run(t, rec, im, "used", i)
		}
		// Corrupt input whose streams hold more symbols than fit, with the arguments of Decompress4X:
		// the last iteration starts up to portStep-1 bytes behind limit.
		for i := 0; i < 48; i++ {
			dst := 17 + i*(1+i%3*5)
			j, _ := portStreams(rng, i, portMaxLog-i%2, 60, 2*dst+200, false)
			j.every = (dst + 3) / 4
			j.limit = j.every - 4
			j.size = 3*j.every + (j.limit+portStep-1)/portStep*portStep + portStep
			j.run(t, rec, im, "overlong", i)
		}
		// Reader states that do not match the input.
		for i := 0; i < 120; i++ {
			j := portJob{code: newPortCode(rng, i, portMaxLog, 100, false), every: 150, limit: rng.IntN(140), size: 620}
			for s := range j.br {
				j.br[s] = randomReader(rng, i, 40+rng.IntN(60), 4+i%3*16)
			}
			if i%3 == 0 { // more than the fast loop needs, up to the end of the slice
				for s := range j.br {
					j.br[s] = randomReader(rng, i, 100+rng.IntN(60), 90)
				}
				j.br[i/3%4].off = uint(len(j.br[i/3%4].in))
			}
			if i%4 == 3 { // only one of them is wrong
				j, _ = portStreams(rng, i, portMaxLog, 60, 800, false)
				b := &j.br[i/4%4]
				switch i / 16 % 4 {
				case 0:
					b.value ^= 1 << 63
				case 1:
					b.value |= 1 // a bit below the used ones
				case 2:
					b.bitsRead++
				case 3:
					for s := range j.br {
						j.br[s].skewed(i / 4 % 4)
					}
				}
			}
			j.run(t, rec, im, "state", i)
		}
	})
}

// TestPortCoincidence has readers whose value is not what the input holds, but equals
// another number that is at hand in the check for this case.
func TestPortCoincidence(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(2)
		for i := 0; i < 60; i++ {
			coincide := func(b *bitReaderShifted) {
				if i%6 == 5 { // all 64 bits are used, and they were zero
					b.value, b.bitsRead = 0, 64
					clear(b.in[b.off:min(int(b.off)+8, len(b.in))])
					return
				}
				b.bitsRead &= 31
				b.value = uint64(uintptr(unsafe.Pointer(&b.in[0])))
				if n := i % 6; n >= 2 {
					b.value = uint64((len(b.in) - 8 - int(b.off)) | (int(b.off) - 12 - 4*(n-2)))
				}
				if i%6 > 0 {
					b.value <<= b.bitsRead
				}
			}
			j := portJob{code: newPortCode(rng, i, portMaxLog, 100, false), every: 150, limit: 140, size: 620}
			for s := range j.br {
				j.br[s] = randomReader(rng, i+s, 100+rng.IntN(60), 60)
				if j.br[s].off > 90 {
					j.br[s].off = 90
				}
				coincide(&j.br[s])
			}
			j.run(t, nil, im, "coincidence", i)
		}
	})
}

// TestPortLeftover calls twice without Case in between. The value of the second readers is
// an input address of the first call, which may still be in a register, and stands in the
// input as well, but not at off.
func TestPortLeftover(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(3)
		for i := 0; i < 40; i++ {
			code := newPortCode(rng, i, portMaxLog, 100, false)
			var br, ref [2][4]bitReaderShifted
			var ctx [2]decompress4xContext
			var out, want [2][]byte
			decoded := 0
			for n := range ctx {
				every, limit := 120+rng.IntN(20), 100
				for s := range br[n] {
					b := randomReader(rng, i+s, 160+rng.IntN(60), 60)
					b.off = min(b.off, 100)
					if n == 1 {
						b.value, b.bitsRead = uint64(uintptr(unsafe.Pointer(&ref[0][3].in[0])))+uint64(ref[0][3].off)-uint64(i%2*4), 0
						binary.LittleEndian.PutUint64(b.in[every:], b.value)
					}
					br[n][s] = b
				}
				ref[n] = br[n]
				out[n], want[n] = golden.Place[byte](i, 600), golden.Buf[byte](600)
				copy(want[n], out[n])
				peek := uint8(64 - code.log)
				decoded = ref4x(&ref[n], peek, want[n], every, code.tbl, limit)
				ctx[n] = decompress4xContext{pbr: &br[n], peekBits: peek, out: &out[n][0], dstEvery: every, tbl: &code.tbl[0], limit: &out[n][limit]}
			}
			im.Fn(&ctx[0])
			im.Fn(&ctx[1])
			if d := golden.Diff(out[1], want[1]); d != "" || ctx[1].decoded != decoded {
				t.Fatalf("%s %d: decoded %d, want %d, output %s", im.Name, i, ctx[1].decoded, decoded, d)
			}
		}
	})
}

// go4x is the loop of the portable decompress4X of klauspost/compress/huff0.
//
// Copyright 2018 Klaus Post. All rights reserved.
// Use of this source code is governed by a BSD-style license.
func go4x(br *[4]bitReaderShifted, peek uint8, out []byte, every int, tbl *[1 << 11]dEntrySingle, limit int) int {
	type state struct {
		value uint64
		used  uint8
		off   uint
	}
	var s [4]state
	for i := range s {
		s[i] = state{br[i].value, br[i].bitsRead, br[i].off}
	}
	s0, s1, s2, s3 := s[0], s[1], s[2], s[3]
	fill := func(s state, in []byte) state {
		if s.used < 32 {
			return s
		}
		v := in[s.off-4:]
		s.used -= 32
		s.value |= uint64(binary.LittleEndian.Uint32(v)) << (s.used & 63)
		s.off -= 4
		return s
	}
	dec := func(s state) (state, uint8) {
		v := tbl[(s.value>>(peek&63))&(1<<11-1)].entry
		s.used += uint8(v)
		s.value <<= v & 63
		return s, uint8(v >> 8)
	}
	o0, o1, o2, o3 := out, out[every:], out[2*every:], out[3*every:]
	at := 0
	for at < limit && s0.off >= 4 && s1.off >= 4 && s2.off >= 4 && s3.off >= 4 {
		s0, s1, s2, s3 = fill(s0, br[0].in), fill(s1, br[1].in), fill(s2, br[2].in), fill(s3, br[3].in)
		d0, d1, d2, d3 := o0[at:at+portStep], o1[at:at+portStep], o2[at:at+portStep], o3[at:at+portStep]
		for k := range d0 {
			s0, d0[k] = dec(s0)
			s1, d1[k] = dec(s1)
			s2, d2[k] = dec(s2)
			s3, d3[k] = dec(s3)
		}
		at += portStep
	}
	for i, s := range []state{s0, s1, s2, s3} {
		br[i].value, br[i].bitsRead, br[i].off = s.value, s.used, s.off
	}
	return 4 * at
}

// TestPortLimits has the shortest table, two codes of one bit.
func TestPortLimits(t *testing.T) {
	rec := golden.Open(t, "limits")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(4)
		for i := range 60 {
			n := 400 + 53*i
			if i%6 == 5 { // long enough for every variant of the loop
				n = 24000
			}
			j, _ := portStreams(rng, i, 1, 2, n, false)
			j.limit -= i % 9
			j.run(t, rec, im, "log1", i)
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{512, 4096, 65536} {
		const jobs = 8
		rng := golden.NewRand(2)
		var js [jobs]portJob
		bytesOut := 0
		var tables [jobs][1 << 11]dEntrySingle
		for i := range js {
			var plain []byte
			js[i], plain = portStreams(rng, 0, portMaxLog, 180, n, false)
			copy(tables[i][:], js[i].code.tbl)
			var ctx portJob = js[i]
			out := make([]byte, js[i].size)
			bytesOut += ref4x(&ctx.br, uint8(64-ctx.code.log), out, ctx.every, ctx.code.tbl, ctx.limit)
			if !bytes.Equal(out[:32], plain[:32]) {
				b.Fatal("wrong test data")
			}
		}
		out := make([]byte, n+8)
		label := fmt.Sprint("n", n)
		golden.Bench(b, impls, label, bytesOut/jobs, func(fn portFn, N int) {
			ctx := new(decompress4xContext)
			br := new([4]bitReaderShifted)
			for i := 0; i < N; i++ {
				j := &js[i%jobs]
				*br = j.br
				*ctx = decompress4xContext{pbr: br, peekBits: uint8(64 - j.code.log), out: &out[0], dstEvery: j.every, tbl: &tables[i%jobs][0], limit: &out[j.limit]}
				fn(ctx)
			}
		})
		golden.Ref(b, "go", label, bytesOut/jobs, func(N int) {
			for i := 0; i < N; i++ {
				j := &js[i%jobs]
				br := j.br
				go4x(&br, uint8(64-j.code.log), out, j.every, &tables[i%jobs], j.limit)
			}
		})
	}
}
