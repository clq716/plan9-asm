//go:build (amd64 || arm64) && !appengine && !noasm && gc

package huff0

import (
	"bytes"
	"testing"
	"unsafe"
)

func check1xLayout(t *testing.T) {
	t.Helper()
	if unsafe.Sizeof(decompress1xContext{}) != ctx1WantSize {
		t.Fatalf("sizeof decompress1xContext = %d, want %d", unsafe.Sizeof(decompress1xContext{}), ctx1WantSize)
	}
	if unsafe.Sizeof(bitReaderShifted{}) != 48 {
		t.Fatalf("sizeof bitReaderShifted = %d, want 48", unsafe.Sizeof(bitReaderShifted{}))
	}
	checks := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"pbr", unsafe.Offsetof(decompress1xContext{}.pbr), 0},
		{"peekBits", unsafe.Offsetof(decompress1xContext{}.peekBits), 8},
		{"out", unsafe.Offsetof(decompress1xContext{}.out), 16},
		{"outCap", unsafe.Offsetof(decompress1xContext{}.outCap), 24},
		{"tbl", unsafe.Offsetof(decompress1xContext{}.tbl), 32},
		{"decoded", unsafe.Offsetof(decompress1xContext{}.decoded), 40},
		{"ilowest", unsafe.Offsetof(decompress1xContext{}.ilowest), 48},
		{"ip", unsafe.Offsetof(decompress1xContext{}.ip), 56},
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

func build1xState(t *testing.T, sample string) (comp, plain []byte, tbl []dEntrySingle, tableLog uint8, br bitReaderShifted, remain []byte) {
	t.Helper()
	comp, plain = loadSample(t, sample)
	var err error
	tbl, tableLog, remain, err = parseTable(comp)
	if err != nil {
		t.Fatalf("parseTable: %v", err)
	}
	if err := br.init(remain); err != nil {
		t.Fatalf("br.init: %v", err)
	}
	if !br.canUseAsm() {
		t.Fatalf("sample %s cannot use asm (off=%d)", sample, br.off)
	}
	br.prepareForAsm()
	return
}

func test1xKernel(t *testing.T, tag string, fn func(*decompress1xContext), sample string, wantTableLog uint8, nSyms int) {
	t.Helper()
	check1xLayout(t)
	_, plain, tbl, tableLog, br, remain := build1xState(t, sample)
	if tableLog != wantTableLog {
		t.Fatalf("%s: sample tableLog=%d, want %d", tag, tableLog, wantTableLog)
	}
	_ = remain
	dst := make([]byte, len(plain))
	maxDecodedSize := cap(dst)
	decoded := 0
	if maxDecodedSize >= 16 && br.canUseAsm() {
		ctx := decompress1xContext{
			pbr:      &br,
			out:      &dst[0],
			outCap:   maxDecodedSize,
			peekBits: uint8((64 - int(tableLog)) & 63),
			tbl:      &tbl[0],
			ilowest:  &remain[0],
			ip:       &br.in[br.off],
		}
		fn(&ctx)
		decoded = ctx.decoded
	}
	if decoded <= 0 {
		t.Fatalf("%s/%s: kernel decoded %d (did not enter inner loop)", tag, sample, decoded)
	}
	if decoded%nSyms != 0 {
		t.Fatalf("%s/%s: decoded=%d not a multiple of %d", tag, sample, decoded, nSyms)
	}
	if decoded > len(plain) {
		t.Fatalf("%s/%s: decoded=%d exceeds plaintext %d", tag, sample, decoded, len(plain))
	}
	// Bytes written by the kernel must be the matching plaintext prefix.
	if !bytes.Equal(dst[:decoded], plain[:decoded]) {
		for j := range dst[:decoded] {
			if dst[j] != plain[j] {
				t.Fatalf("%s/%s: kernel byte %d = %#x want %#x", tag, sample, j, dst[j], plain[j])
			}
		}
	}
	// Continue with the Go tail exactly as upstream Decompress1X does. This
	// also verifies the reader state advanced by the asm (write pointer,
	// bit container and consumed bit count).
	out := dst[:decoded]
	tlMask := uint16(1<<tableLog - 1)
	bitsLeft := br.remaining()
	for bitsLeft > 0 {
		br.fill()
		if len(out) >= maxDecodedSize {
			t.Fatalf("%s/%s: ErrMaxDecodedSizeExceeded during tail", tag, sample)
		}
		v := tbl[int(br.peekBitsFast(tableLog))&int(tlMask)].entry
		nBits := uint8(v)
		br.advance(nBits)
		bitsLeft -= uint(nBits)
		out = append(out, uint8(v>>8))
	}
	if err := br.close(); err != nil {
		t.Fatalf("%s/%s: br.close: %v", tag, sample, err)
	}
	if len(out) != len(plain) || !bytes.Equal(out, plain) {
		t.Fatalf("%s/%s: full output differs (len=%d want %d)", tag, sample, len(out), len(plain))
	}

	// Boundary: zero output room => no iterations, no writes, reader untouched.
	_, plain, tbl, tableLog, br, remain = build1xState(t, sample)
	outb := make([]byte, len(plain))
	for i := range outb {
		outb[i] = 0xee
	}
	off0, val0, bits0 := br.off, br.value, br.bitsRead
	ctx := decompress1xContext{
		pbr: &br, out: &outb[0], outCap: 0,
		peekBits: uint8((64 - int(tableLog)) & 63), tbl: &tbl[0],
		ilowest: &remain[0], ip: &br.in[br.off],
	}
	fn(&ctx)
	if ctx.decoded != 0 {
		t.Fatalf("%s outCap=0 boundary: decoded=%d, want 0", tag, ctx.decoded)
	}
	if br.off != off0 || br.value != val0 || br.bitsRead != bits0 {
		t.Fatalf("%s outCap=0 boundary: reader state changed", tag)
	}
	for i, v := range outb {
		if v != 0xee {
			t.Fatalf("%s outCap=0 boundary: output modified at %d", tag, i)
		}
	}

	// Boundary: input window at ilowest => zero iterations, no writes.
	_, plain, tbl, tableLog, br, remain = build1xState(t, sample)
	for i := range outb {
		outb[i] = 0xee
	}
	off0, val0, bits0 = br.off, br.value, br.bitsRead
	ip := &br.in[br.off]
	ctx = decompress1xContext{
		pbr: &br, out: &outb[0], outCap: len(outb),
		peekBits: uint8((64 - int(tableLog)) & 63), tbl: &tbl[0],
		ilowest: ip, ip: ip,
	}
	fn(&ctx)
	if ctx.decoded != 0 {
		t.Fatalf("%s input boundary: decoded=%d, want 0", tag, ctx.decoded)
	}
	if br.off != off0 || br.value != val0 || br.bitsRead != bits0 {
		t.Fatalf("%s input boundary: reader state changed", tag)
	}
	for i, v := range outb {
		if v != 0xee {
			t.Fatalf("%s input boundary: output modified at %d", tag, i)
		}
	}
}

func bench1xKernel(b *testing.B, fn func(*decompress1xContext), sample string, wantTableLog uint8) {
	comp, plain := loadSample(b, sample)
	tbl, tableLog, remain, err := parseTable(comp)
	if err != nil {
		b.Fatalf("parseTable: %v", err)
	}
	if tableLog != wantTableLog {
		b.Fatalf("sample tableLog=%d, want %d", tableLog, wantTableLog)
	}
	var tmplBR bitReaderShifted
	if err := tmplBR.init(remain); err != nil {
		b.Fatalf("br.init: %v", err)
	}
	if !tmplBR.canUseAsm() {
		b.Fatalf("sample cannot use asm")
	}
	tmplBR.prepareForAsm()
	peek := uint8((64 - int(tableLog)) & 63)
	dst := make([]byte, len(plain))
	const batch = 2048
	type state struct {
		br  bitReaderShifted
		ctx decompress1xContext
	}
	pool := make([]state, batch)
	reset := func(n int) {
		for i := 0; i < n; i++ {
			pool[i].br = tmplBR
			pool[i].ctx = decompress1xContext{
				pbr: &pool[i].br, out: &dst[0], outCap: len(dst),
				peekBits: peek, tbl: &tbl[0], ilowest: &remain[0], ip: &pool[i].br.in[pool[i].br.off],
			}
		}
	}
	reset(batch)
	b.SetBytes(int64(len(plain)))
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
		if pool[i].ctx.decoded <= 0 {
			b.Fatalf("kernel did not enter inner loop")
		}
		if !bytes.Equal(dst[:pool[i].ctx.decoded], plain[:pool[i].ctx.decoded]) {
			b.Fatalf("kernel output differs from plaintext")
		}
	}
	sinkHuff0 = dst[0]
}
