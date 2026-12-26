//go:build amd64 || arm64

package huff0

import (
	"bytes"
	"math/rand"
	"testing"
	"unsafe"
)

// Mirrors of the upstream huff0 types referenced by the corpus assembly
// (field order == upstream struct order so layouts match).
type dEntrySingle struct{ entry uint16 }

type bitReaderShifted struct {
	in       []byte
	off      uint
	value    uint64
	bitsRead uint8
}

type decompress4xContext struct {
	pbr      *[4]bitReaderShifted
	peekBits uint8
	out      *byte
	dstEvery int
	tbl      *dEntrySingle
	decoded  int
	limit    *byte
	ilowest  *byte
	ip       [4]*byte
	inner    *byte
}

func checkContextLayout(t *testing.T) {
	t.Helper()
	if unsafe.Sizeof(decompress4xContext{}) != 104 {
		t.Fatalf("sizeof decompress4xContext = %d, want 104", unsafe.Sizeof(decompress4xContext{}))
	}
	checks := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"pbr", unsafe.Offsetof(decompress4xContext{}.pbr), 0},
		{"peekBits", unsafe.Offsetof(decompress4xContext{}.peekBits), 8},
		{"out", unsafe.Offsetof(decompress4xContext{}.out), 16},
		{"dstEvery", unsafe.Offsetof(decompress4xContext{}.dstEvery), 24},
		{"tbl", unsafe.Offsetof(decompress4xContext{}.tbl), 32},
		{"decoded", unsafe.Offsetof(decompress4xContext{}.decoded), 40},
		{"limit", unsafe.Offsetof(decompress4xContext{}.limit), 48},
		{"ilowest", unsafe.Offsetof(decompress4xContext{}.ilowest), 56},
		{"ip", unsafe.Offsetof(decompress4xContext{}.ip), 64},
		{"inner", unsafe.Offsetof(decompress4xContext{}.inner), 96},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Fatalf("offsetof %s = %d, want %d", c.name, c.got, c.want)
		}
	}
}

func beLoad64(b []byte, i int) uint64 {
	return uint64(b[i]) | uint64(b[i+1])<<8 | uint64(b[i+2])<<16 | uint64(b[i+3])<<24 |
		uint64(b[i+4])<<32 | uint64(b[i+5])<<40 | uint64(b[i+6])<<48 | uint64(b[i+7])<<56
}

func brInit(b *bitReaderShifted, in []byte) {
	b.in = in
	b.off = uint(len(in))
	v := in[len(in)-1]
	b.bitsRead = 64
	b.value = 0
	if len(in) >= 8 {
		b.value = beLoad64(in, int(b.off)-8)
		b.bitsRead = 0
		b.off -= 8
	}
	// advance past the end marker: 8 - highbit(v) bits
	hb := 0
	for i := 7; i >= 0; i-- {
		if v&(1<<uint(i)) != 0 {
			hb = i
			break
		}
	}
	adv := 8 - uint8(hb)
	b.bitsRead += adv
	b.value <<= adv & 63
}

func (b *bitReaderShifted) prepare() {
	if b.bitsRead >= 8 {
		b.off--
		b.value = beLoad64(b.in, int(b.off))
		b.bitsRead -= 8
	}
}

func (b *bitReaderShifted) canUse() bool { return b.off >= 8 }

func (b *bitReaderShifted) restore() error {
	off := int(b.off)
	// trailing zero count of value == consumed bits (asm sentinel)
	v := b.value
	consumed := uint(0)
	if v == 0 {
		consumed = 64
	} else {
		for v&1 == 0 {
			consumed++
			v >>= 1
		}
	}
	if off < 0 {
		if off < -7 {
			return errUnderrun
		}
		consumed += uint(-off) * 8
		if consumed > 64 {
			return errUnderrun
		}
		off = 0
	}
	if off+8 > len(b.in) {
		return errOverrun
	}
	b.off = uint(off)
	b.bitsRead = uint8(consumed)
	if consumed >= 64 {
		b.value = 0
	} else {
		b.value = beLoad64(b.in, off) << consumed
	}
	return nil
}

var errUnderrun = errStr("stream underrun")
var errOverrun = errStr("stream overrun")

type errStr string

func (e errStr) Error() string { return string(e) }

// setup builds a uniform-table context: every table entry decodes to
// tableByte using nbits bits, so the expected output is tableByte repeated.
func setup(rng *rand.Rand, tableLog int, nSyms int, nbits uint8, tableByte byte, streamLen int) (*decompress4xContext, []byte, *[4]bitReaderShifted) {
	tblSize := 1 << tableLog
	tbl := make([]dEntrySingle, tblSize)
	entry := uint16(nbits) | uint16(tableByte)<<8
	for i := range tbl {
		tbl[i].entry = entry
	}
	var brs [4]bitReaderShifted
	var streams [4][]byte
	for i := 0; i < 4; i++ {
		s := make([]byte, streamLen)
		rng.Read(s)
		s[len(s)-1] |= 0xc0 // end marker: high bit set
		streams[i] = s
		brInit(&brs[i], s)
		brs[i].prepare()
	}
	dstEvery := streamLen * 4
	out := make([]byte, dstEvery*4) // total output: 4 streams of dstEvery each
	ctx := &decompress4xContext{
		pbr:      &brs,
		peekBits: uint8((64 - tableLog) & 63),
		out:      &out[0],
		dstEvery: dstEvery,
		tbl:      &tbl[0],
		limit:    &out[dstEvery-nSyms-2],
		ilowest:  &streams[0][0],
	}
	for i := 0; i < 4; i++ {
		ctx.ip[i] = &brs[i].in[brs[i].off]
	}
	return ctx, out, &brs
}

func checkResult(t *testing.T, tag string, ctx *decompress4xContext, out []byte, tableByte byte) {
	t.Helper()
	decoded := ctx.decoded
	if decoded <= 0 || decoded%(5*4) != 0 {
		t.Fatalf("%s: decoded=%d not multiple of %d*4", tag, decoded, 5)
	}
	if decoded > ctx.dstEvery*4 {
		t.Fatalf("%s: decoded=%d exceeds output", tag, decoded)
	}
	perStream := decoded / 4
	if perStream > ctx.dstEvery {
		t.Fatalf("%s: perStream=%d exceeds dstEvery=%d", tag, perStream, ctx.dstEvery)
	}
	want := bytes.Repeat([]byte{tableByte}, perStream)
	for i := 0; i < 4; i++ {
		seg := out[ctx.dstEvery*i : ctx.dstEvery*i+perStream]
		if !bytes.Equal(seg, want) {
			for j, b := range seg {
				if b != tableByte {
					t.Fatalf("%s: stream %d out[%d]=%#x want %#x", tag, i, j, b, tableByte)
				}
			}
		}
	}
	for i := 0; i < 4; i++ {
		if err := ctx.pbr[i].restore(); err != nil {
			t.Fatalf("%s: stream %d restore: %v", tag, i, err)
		}
	}
}

func benchmarkD4xP(b *testing.B, fn func(*decompress4xContext)) {
	rng := rand.New(rand.NewSource(743))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// fresh context per call: the asm consumes its input windows, so a
		// reused context would spin on exhausted streams
		ctx, _, _ := setup(rng, 11, 5, 8, 0x5a, 4096)
		fn(ctx)
	}
}
