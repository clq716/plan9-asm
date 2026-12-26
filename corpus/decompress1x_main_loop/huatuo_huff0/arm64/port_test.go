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

type portFn = func(ctx *decompress1xContext)

const (
	portMaxLog = 11 // longest code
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

// ref1x is the loop as klauspost/compress describes it, on slices: four
// symbols per iteration while at least eight bytes are unread, -1 if the output
// has no more room than four bytes.
func ref1x(br *bitReaderShifted, peek uint8, out []byte, tbl []dEntrySingle) int {
	if len(out) < 4 {
		return -1
	}
	at := 0
	for br.off >= 8 {
		if at+4 >= len(out) {
			return -1
		}
		for k := 0; k < 4; k++ {
			if k%2 == 0 {
				br.refill32(31)
			}
			out[at] = br.symbol(tbl, peek)
			at++
		}
	}
	return at
}

func portRun(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, k int, code *portCode, in bitReaderShifted, size int) {
	peek := uint8(64 - code.log)
	want := golden.Buf[byte](size)
	out := golden.Place[byte](k, size)
	copy(want, out)
	ref := in
	decoded := ref1x(&ref, peek, want, code.tbl)
	if decoded < 0 {
		ref = in // not stored on failure
	}
	br := golden.New[bitReaderShifted](k)
	*br = in
	ctx := golden.New[decompress1xContext](k + 1)
	*ctx = decompress1xContext{pbr: br, peekBits: peek, out: unsafe.SliceData(out), outCap: size, tbl: &code.tbl[0], decoded: -5}
	keep := *ctx
	state := func(b *bitReaderShifted) [3]uint64 {
		return [3]uint64{uint64(b.off), b.value, uint64(b.bitsRead)}
	}
	var c *golden.Case
	if rec != nil {
		c = rec.Case(im.Name, group, code.tbl, in.in, state(&in), size, peek)
	}
	im.Fn(ctx)
	if ctx.decoded != decoded {
		t.Fatalf("%s %s: decoded %d, want %d", im.Name, group, ctx.decoded, decoded)
	}
	if d := golden.Diff(out, want); d != "" {
		t.Fatalf("%s %s: output %s", im.Name, group, d)
	}
	if got, want := state(br), state(&ref); got != want {
		t.Fatalf("%s %s: reader %x want %x", im.Name, group, got, want)
	}
	keep.decoded = decoded
	if *ctx != keep {
		t.Fatalf("%s %s: context changed", im.Name, group)
	}
	if c != nil {
		c.Out(ctx.decoded, out, state(br))
	}
}

// portStream compresses n or more random symbols to at least min bytes.
func portStream(rng *rand.Rand, k, log, syms, n, min int, skew bool) (code *portCode, br bitReaderShifted, plain []byte) {
	code = newPortCode(rng, k, log, syms, skew)
	for {
		in, plain := code.encode(rng, k, n, skew)
		if len(in) >= min {
			br.start(in)
			return code, br, plain
		}
		n += n / 2 // few steps, the buffers are reused
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for i := 0; i < 500; i++ {
			log := 2 + i%(portMaxLog-1)
			code, br, plain := portStream(rng, i, log, 2+rng.IntN(min(255, 1<<log-1)), 8+i, 8, i%3 == 0)
			size := len(plain)
			group := "stream"
			switch {
			case i%5 == 4: // the output is full first, with every remainder
				size = rng.IntN(len(plain) + 1)
				group = "full"
			case i%5 == 3: // up to 64 bits used
				br.use(code, rng.IntN(12))
				group = "used"
			}
			portRun(t, rec, im, fmt.Sprint(group, log), i, code, br, size)
		}
		for size := 0; size < 80; size++ {
			code, br, _ := portStream(rng, size, portMaxLog, 100, 100, []int{60, 120, 600}[size%3], false)
			portRun(t, rec, im, "size", size, code, br, size)
		}
		for i := 0; i < 24; i++ { // long enough for every variant of the loop
			log := portMaxLog - i%3*i%(portMaxLog-3)
			code, br, plain := portStream(rng, i, log, 2+rng.IntN(min(255, 1<<log-1)), 600, 500+20*i, i%3 == 0)
			portRun(t, rec, im, "long", i, code, br, len(plain)-i%4*100)
		}
		// Reader states that do not match the input.
		for i := 0; i < 250; i++ {
			code, br, _ := portStream(rng, i, portMaxLog, 60, 200, 110, false)
			switch i % 5 {
			case 0:
				br.value ^= 1 << 63
			case 1:
				br.value |= 1 // a bit below the used ones
			case 2:
				br.bitsRead++
			case 3:
				br = randomReader(rng, i, 8+rng.IntN(90), 0)
				if i%2 == 0 { // more than the fast loop needs, up to the end of the slice
					br = randomReader(rng, i/10, 110+rng.IntN(90), 100)
					br.off = uint(len(br.in))
				}
			case 4:
				br.skewed(i / 5 % 4)
			}
			portRun(t, rec, im, "state", i, code, br, 300+rng.IntN(100))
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
			code := newPortCode(rng, i, portMaxLog, 100, false)
			br := randomReader(rng, i, 100+rng.IntN(60), 60)
			br.off = min(br.off, 90)
			coincide(&br)
			portRun(t, nil, im, "coincidence", i, code, br, 400)
		}
	})
}

// TestPortLeftover calls twice without Case in between. The value of the second reader is
// an input address of the first call, which may still be in a register, and stands in the
// input as well, but not at off.
func TestPortLeftover(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(3)
		for i := 0; i < 40; i++ {
			code := newPortCode(rng, i, portMaxLog, 100, false)
			var br, ref [2]bitReaderShifted
			var ctx [2]decompress1xContext
			var out, want [2][]byte
			decoded := 0
			for n := range ctx {
				b := randomReader(rng, i, 300+rng.IntN(60), 60)
				b.off = min(b.off, 100)
				size := 280 + rng.IntN(10)
				if n == 1 {
					b.value, b.bitsRead = uint64(uintptr(unsafe.Pointer(&ref[0].in[0])))+uint64(ref[0].off)-uint64(i%2*4), 0
					binary.LittleEndian.PutUint64(b.in[size-4:], b.value)
				}
				br[n], ref[n] = b, b
				out[n], want[n] = golden.Place[byte](i, size), golden.Buf[byte](size)
				copy(want[n], out[n])
				peek := uint8(64 - code.log)
				decoded = ref1x(&ref[n], peek, want[n], code.tbl)
				ctx[n] = decompress1xContext{pbr: &br[n], peekBits: peek, out: &out[n][0], outCap: size, tbl: &code.tbl[0]}
			}
			im.Fn(&ctx[0])
			im.Fn(&ctx[1])
			if d := golden.Diff(out[1], want[1]); d != "" || ctx[1].decoded != decoded {
				t.Fatalf("%s %d: decoded %d, want %d, output %s", im.Name, i, ctx[1].decoded, decoded, d)
			}
		}
	})
}

// go1x is the loop of Decompress1X of klauspost/compress/huff0.
//
// Copyright 2018 Klaus Post. All rights reserved.
// Use of this source code is governed by a BSD-style license.
func go1x(br *bitReaderShifted, peek uint8, out []byte, tbl *[1 << 11]dEntrySingle) int {
	value, used, off := br.value, br.bitsRead, br.off
	at := 0
	for off >= 8 {
		if at+4 >= len(out) {
			return -1
		}
		d := out[at : at+4 : at+4]
		if used >= 32 {
			v := br.in[off-4:]
			used -= 32
			value |= uint64(binary.LittleEndian.Uint32(v)) << (used & 63)
			off -= 4
		}
		v := tbl[(value>>(peek&63))&(1<<11-1)].entry
		used += uint8(v)
		value <<= v & 63
		d[0] = uint8(v >> 8)
		v = tbl[(value>>(peek&63))&(1<<11-1)].entry
		used += uint8(v)
		value <<= v & 63
		d[1] = uint8(v >> 8)
		if used >= 32 {
			v := br.in[off-4:]
			used -= 32
			value |= uint64(binary.LittleEndian.Uint32(v)) << (used & 63)
			off -= 4
		}
		v = tbl[(value>>(peek&63))&(1<<11-1)].entry
		used += uint8(v)
		value <<= v & 63
		d[2] = uint8(v >> 8)
		v = tbl[(value>>(peek&63))&(1<<11-1)].entry
		used += uint8(v)
		value <<= v & 63
		d[3] = uint8(v >> 8)
		at += 4
	}
	br.value, br.bitsRead, br.off = value, used, off
	return at
}

// TestPortLimits has the shortest table (two codes of one bit) and readers with all 64
// bits used, whose refills reach the start of the input within one iteration.
func TestPortLimits(t *testing.T) {
	rec := golden.Open(t, "limits")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(4)
		for i := range 60 {
			n := 64 + 13*i
			if i%6 == 5 { // long enough for every variant of the loop
				n = 6000
			}
			code, br, plain := portStream(rng, i, 1, 2, n, 8, false)
			portRun(t, rec, im, "log1", i, code, br, len(plain)-i%3*5)
		}
		for i := range 192 {
			code := newPortCode(rng, i, 1+i%portMaxLog, 2, false)
			br := randomReader(rng, i, 8+i%24, 0)
			br.off, br.value, br.bitsRead = uint(8+i%min(5, len(br.in)-7)), 0, 64
			portRun(t, rec, im, "used64", i, code, br, 5+rng.IntN(60))
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{64, 256, 2048, 65536} {
		const jobs = 8
		type job struct {
			code *portCode
			br   bitReaderShifted
		}
		rng := golden.NewRand(2)
		var js [jobs]job
		var tables [jobs][1 << 11]dEntrySingle
		bytesOut := 0
		out := make([]byte, n)
		for i := range js {
			var plain []byte
			js[i].code, js[i].br, plain = portStream(rng, 0, portMaxLog, 180, n, 0, false)
			copy(tables[i][:], js[i].code.tbl)
			br := js[i].br
			m := ref1x(&br, 64-portMaxLog, out, js[i].code.tbl)
			if m < 4 || !bytes.Equal(out[:m], plain[:m]) {
				b.Fatal("wrong test data")
			}
			bytesOut += m
		}
		label := fmt.Sprint("n", n)
		golden.Bench(b, impls, label, bytesOut/jobs, func(fn portFn, N int) {
			ctx := new(decompress1xContext)
			br := new(bitReaderShifted)
			for i := 0; i < N; i++ {
				j := &js[i%jobs]
				*br = j.br
				*ctx = decompress1xContext{pbr: br, peekBits: 64 - portMaxLog, out: &out[0], outCap: n, tbl: &tables[i%jobs][0]}
				fn(ctx)
			}
		})
		golden.Ref(b, "go", label, bytesOut/jobs, func(N int) {
			for i := 0; i < N; i++ {
				br := js[i%jobs].br
				go1x(&br, 64-portMaxLog, out, &tables[i%jobs])
			}
		})
	}
}
