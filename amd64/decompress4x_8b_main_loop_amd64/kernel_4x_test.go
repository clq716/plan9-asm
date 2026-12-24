//go:build amd64 && !appengine && !noasm && gc

package huff0

import (
	"bytes"
	"testing"
	"unsafe"
)

func checkOld4xLayout(t *testing.T) {
	t.Helper()
	if unsafe.Sizeof(decompress4xContext{}) != ctx4WantSize {
		t.Fatalf("sizeof decompress4xContext = %d, want %d", unsafe.Sizeof(decompress4xContext{}), ctx4WantSize)
	}
	if unsafe.Sizeof(bitReaderShifted{}) != 48 {
		t.Fatalf("sizeof bitReaderShifted = %d, want 48", unsafe.Sizeof(bitReaderShifted{}))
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
		{"bitReaderShifted.off", unsafe.Offsetof(bitReaderShifted{}.off), 24},
		{"bitReaderShifted.value", unsafe.Offsetof(bitReaderShifted{}.value), 32},
		{"bitReaderShifted.bitsRead", unsafe.Offsetof(bitReaderShifted{}.bitsRead), 40},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Fatalf("offsetof %s = %d, want %d", c.name, c.got, c.want)
		}
	}
}

func buildOld4xCtx(t testingTB, comp []byte, plainSize int, wantTableLog uint8) (*decompress4xContext, *[4]bitReaderShifted, []byte, []dEntrySingle) {
	t.Helper()
	tbl, tableLog, remain, err := parseTable(comp)
	if err != nil {
		t.Fatalf("parseTable: %v", err)
	}
	if tableLog != wantTableLog {
		t.Fatalf("sample tableLog=%d, want %d", tableLog, wantTableLog)
	}
	if len(remain) < 6+4 {
		t.Fatalf("stream too short after table: %d", len(remain))
	}
	dstEvery := (plainSize + 3) / 4
	out := make([]byte, plainSize)
	var brs [4]bitReaderShifted
	start := 6
	for i := 0; i < 3; i++ {
		length := int(remain[i*2]) | int(remain[i*2+1])<<8
		if start+length >= len(remain) {
			t.Fatalf("stream %d length %d out of range", i, length)
		}
		if err := brs[i].init(remain[start : start+length]); err != nil {
			t.Fatalf("br[%d].init: %v", i, err)
		}
		start += length
	}
	if err := brs[3].init(remain[start:]); err != nil {
		t.Fatalf("br[3].init: %v", err)
	}
	if !(len(out) > 4*4 && !(brs[0].off < 4 || brs[1].off < 4 || brs[2].off < 4 || brs[3].off < 4)) {
		t.Fatalf("sample does not satisfy upstream asm entry condition")
	}
	limit := dstEvery - 4
	ctx := &decompress4xContext{
		pbr:      &brs,
		peekBits: uint8((64 - int(tableLog)) & 63),
		out:      &out[0],
		dstEvery: dstEvery,
		tbl:      &tbl[0],
		limit:    &out[limit],
	}
	return ctx, &brs, out, tbl
}

func testOld4xKernel(t *testing.T, tag string, fn func(*decompress4xContext), samples []huff0Sample8b) {
	t.Helper()
	checkOld4xLayout(t)
	for _, s := range samples {
		comp, plain := loadSample(t, s.name)
		ctx, brs, out, tbl := buildOld4xCtx(t, comp, s.size, s.tl)
		fn(ctx)
		decoded := ctx.decoded
		if decoded <= 0 {
			t.Fatalf("%s/%s: kernel decoded %d (did not enter inner loop)", tag, s.name, decoded)
		}
		if decoded%16 != 0 {
			t.Fatalf("%s/%s: decoded=%d not a multiple of 16", tag, s.name, decoded)
		}
		per := decoded / 4
		if per > ctx.dstEvery || per > len(plain) {
			t.Fatalf("%s/%s: perStream=%d exceeds dstEvery=%d", tag, s.name, per, ctx.dstEvery)
		}
		for i := 0; i < 4; i++ {
			got := out[i*ctx.dstEvery : i*ctx.dstEvery+per]
			want := plain[i*ctx.dstEvery : i*ctx.dstEvery+per]
			if !bytes.Equal(got, want) {
				for j := range got {
					if got[j] != want[j] {
						t.Fatalf("%s/%s: stream %d byte %d = %#x want %#x", tag, s.name, i, j, got[j], want[j])
					}
				}
			}
		}
		// Continue exactly as the huatuo version's Decompress4X does.
		outSlice := out[per:]
		decodedTotal := decoded
		remainBytes := ctx.dstEvery - per
		tlMask := uint16(1<<s.tl - 1)
		for i := 0; i < 4; i++ {
			offset := ctx.dstEvery * i
			endsAt := offset + remainBytes
			if endsAt > len(outSlice) {
				endsAt = len(outSlice)
			}
			br := &brs[i]
			bitsLeft := br.remaining()
			for bitsLeft > 0 {
				br.fill()
				if offset >= endsAt {
					t.Fatalf("%s/%s: stream %d overrun", tag, s.name, i)
				}
				val := br.peekBitsFast(s.tl)
				v := tbl[int(val)&int(tlMask)].entry
				nBits := uint8(v)
				br.advance(nBits)
				bitsLeft -= uint(nBits)
				outSlice[offset] = uint8(v >> 8)
				offset++
			}
			if offset != endsAt {
				t.Fatalf("%s/%s: stream %d short output %d != %d", tag, s.name, i, offset, endsAt)
			}
			decodedTotal += offset - ctx.dstEvery*i
			if err := br.close(); err != nil {
				t.Fatalf("%s/%s: br[%d].close: %v", tag, s.name, i, err)
			}
		}
		if decodedTotal != len(out) {
			t.Fatalf("%s/%s: decoded total %d != %d", tag, s.name, decodedTotal, len(out))
		}
		if !bytes.Equal(out, plain) {
			for j := range out {
				if out[j] != plain[j] {
					t.Fatalf("%s/%s: full output differs at %d: %#x want %#x", tag, s.name, j, out[j], plain[j])
				}
			}
		}
	}
}

type huff0Sample8b struct {
	name string
	tl   uint8
	size int
}

func benchOld4xKernel(b *testing.B, fn func(*decompress4xContext), sample string, size int, tl uint8) {
	comp, plain := loadSample(b, sample)
	tmplCtx, tmplBrs, out, _ := buildOld4xCtx(b, comp, size, tl)
	const batch = 2048
	type state struct {
		brs [4]bitReaderShifted
		ctx decompress4xContext
	}
	pool := make([]state, batch)
	reset := func(n int) {
		for i := 0; i < n; i++ {
			pool[i].brs = *tmplBrs
			pool[i].ctx = *tmplCtx
			pool[i].ctx.pbr = &pool[i].brs
		}
	}
	reset(batch)
	b.SetBytes(int64(size))
	b.ReportAllocs()
	b.ResetTimer()
	done := 0
	for done < b.N {
		n := b.N - done
		if n > batch {
			n = batch
		}
		if done > 0 {
			b.StopTimer()
			reset(batch)
			b.StartTimer()
		}
		for i := 0; i < n; i++ {
			fn(&pool[i].ctx)
		}
		done += n
	}
	b.StopTimer()
	last := b.N
	if last > batch {
		last = batch
		if r := b.N % batch; r != 0 {
			last = r
		}
	}
	for i := 0; i < last; i++ {
		decoded := pool[i].ctx.decoded
		if decoded <= 0 || decoded%16 != 0 {
			b.Fatalf("kernel decoded=%d", decoded)
		}
		per := decoded / 4
		for s := 0; s < 4; s++ {
			if !bytes.Equal(out[s*tmplCtx.dstEvery:s*tmplCtx.dstEvery+per], plain[s*tmplCtx.dstEvery:s*tmplCtx.dstEvery+per]) {
				b.Fatalf("kernel output differs from plaintext")
			}
		}
	}
	sinkHuff0 = out[0]
}
