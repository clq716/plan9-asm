package huff0

import (
	"encoding/binary"
	"math/rand"
	"testing"
	"unsafe"
)

// Mirror type definitions from upstream huatuo vendor klauspost/compress/huff0
// decompress_amd64.go / bitreader.go. The asm addresses these fields directly.
type bitReaderShifted struct {
	in       []byte
	off      uint
	value    uint64
	bitsRead uint8
}

type dEntrySingle struct {
	entry uint16
}

type decompress1xContext struct {
	pbr      *bitReaderShifted
	peekBits uint8
	out      *byte
	outCap   int
	tbl      *dEntrySingle
	decoded  int
}

func TestDecompress1xLayout(t *testing.T) {
	if unsafe.Sizeof(bitReaderShifted{}) != 48 {
		t.Fatalf("bitReaderShifted size = %d, want 48", unsafe.Sizeof(bitReaderShifted{}))
	}
	if unsafe.Offsetof(bitReaderShifted{}.off) != 24 ||
		unsafe.Offsetof(bitReaderShifted{}.value) != 32 ||
		unsafe.Offsetof(bitReaderShifted{}.bitsRead) != 40 {
		t.Fatalf("bitReaderShifted offsets: off=%d value=%d bitsRead=%d",
			unsafe.Offsetof(bitReaderShifted{}.off),
			unsafe.Offsetof(bitReaderShifted{}.value),
			unsafe.Offsetof(bitReaderShifted{}.bitsRead))
	}
	if unsafe.Offsetof(decompress1xContext{}.peekBits) != 8 ||
		unsafe.Offsetof(decompress1xContext{}.out) != 16 ||
		unsafe.Offsetof(decompress1xContext{}.outCap) != 24 ||
		unsafe.Offsetof(decompress1xContext{}.tbl) != 32 ||
		unsafe.Offsetof(decompress1xContext{}.decoded) != 40 {
		t.Fatalf("decompress1xContext offsets mismatch: size=%d", unsafe.Sizeof(decompress1xContext{}))
	}
}

const (
	tableLog      = 9
	peekBitsValue = uint8((64 - tableLog) & 63) // 55 for the 512-entry table
)

// fillFast mirrors bitReaderShifted.fillFast exactly (asm fill block).
func fillFast(br *bitReaderShifted) {
	if br.bitsRead < 32 {
		return
	}
	low := binary.LittleEndian.Uint32(br.in[br.off-4:])
	br.value |= uint64(low) << ((br.bitsRead - 32) & 63)
	br.bitsRead -= 32
	br.off -= 4
}

// mirror1x mirrors decompress1x_main_loop_amd64 / _bmi2 bit for bit: outCap<4
// is an error, each iteration needs pos+4 < outCap, fills before v0 and before
// v2, and stops when off<8. peekBits is the shift (64-tableLog); the table
// index is value>>peekBits (top tableLog bits).
func mirror1x(br *bitReaderShifted, peek uint8, out []byte, outCap int, tbl []uint16) int {
	if outCap < 4 {
		return -1
	}
	pos := 0
	for {
		if pos+4 >= outCap {
			return -1
		}
		fillFast(br)
		var acc [4]byte
		acc[0] = uint8(le16(tbl, br) >> 8)
		acc[1] = uint8(le16(tbl, br) >> 8)
		fillFast(br)
		acc[2] = uint8(le16(tbl, br) >> 8)
		acc[3] = uint8(le16(tbl, br) >> 8)
		copy(out[pos:pos+4], acc[:])
		pos += 4
		if br.off < 8 {
			break
		}
	}
	return pos
}

func le16(tbl []uint16, br *bitReaderShifted) uint16 {
	idx := uint16(br.value >> (peekBitsValue & 63))
	v := tbl[idx]
	nb := uint8(v)
	br.bitsRead += nb
	br.value <<= nb & 63
	return v
}

func run1x(t *testing.T, name string, f func(*decompress1xContext)) {
	rng := rand.New(rand.NewSource(2837211))
	for iter := 0; iter < 64; iter++ {
		in := make([]byte, 64)
		rng.Read(in)
		tbl := make([]dEntrySingle, 512)
		tblRaw := unsafe.Slice((*uint16)(unsafe.Pointer(&tbl[0])), 512)
		for i := range tblRaw {
			tblRaw[i] = uint16(rng.Intn(256))<<8 | uint16(1+rng.Intn(9))
		}
		init := &bitReaderShifted{in: in, off: uint(len(in)), value: rng.Uint64(), bitsRead: uint8(rng.Intn(32))}
		outCap := []int{4, 5, 7, 8, 12, 16, 64, 4096}[iter%8]
		outAsm := make([]byte, 4096)
		for i := range outAsm {
			outAsm[i] = 0xCC
		}
		ctx := decompress1xContext{
			pbr: init, peekBits: peekBitsValue, out: &outAsm[0], outCap: outCap, tbl: &tbl[0],
		}
		ref := *init
		f(&ctx)

		outRef := make([]byte, 4096)
		for i := range outRef {
			outRef[i] = 0xCC
		}
		want := mirror1x(&ref, peekBitsValue, outRef, outCap, tblRaw)
		if ctx.decoded != want {
			t.Fatalf("%s iter %d outCap=%d: decoded = %d, want %d", name, iter, outCap, ctx.decoded, want)
		}
		if want >= 0 {
			for i := 0; i < want; i++ {
				if outAsm[i] != outRef[i] {
					t.Fatalf("%s iter %d outCap=%d byte %d: got %#x want %#x", name, iter, outCap, i, outAsm[i], outRef[i])
				}
			}
			if outAsm[want] != 0xCC {
				t.Fatalf("%s iter %d: wrote past decoded size at %d", name, iter, want)
			}
			if init.off != ref.off || init.value != ref.value || init.bitsRead != ref.bitsRead {
				t.Fatalf("%s iter %d: br state mismatch: got (off=%d val=%#x br=%d) want (off=%d val=%#x br=%d)",
					name, iter, init.off, init.value, init.bitsRead, ref.off, ref.value, ref.bitsRead)
			}
		}
	}
}

func TestDecompress1xMainLoopAmd64(t *testing.T) { run1x(t, "amd64", decompress1x_main_loop_amd64) }
func TestDecompress1xMainLoopBmi2(t *testing.T)  { run1x(t, "bmi2", decompress1x_main_loop_bmi2) }

// Size-cap error path: outCap < 4 is rejected before any decode.
func TestDecompress1xMainLoopSizeCap(t *testing.T) {
	rng := rand.New(rand.NewSource(2837212))
	in := make([]byte, 64)
	rng.Read(in)
	tbl := make([]dEntrySingle, 512)
	for _, cap := range []int{0, 1, 3} {
		for name, f := range map[string]func(*decompress1xContext){
			"amd64": decompress1x_main_loop_amd64, "bmi2": decompress1x_main_loop_bmi2,
		} {
			init := &bitReaderShifted{in: in, off: uint(len(in)), value: rng.Uint64(), bitsRead: uint8(rng.Intn(32))}
			outAsm := make([]byte, 8)
			for i := range outAsm {
				outAsm[i] = 0xCC
			}
			ctx := decompress1xContext{pbr: init, peekBits: peekBitsValue, out: &outAsm[0], outCap: cap, tbl: &tbl[0]}
			f(&ctx)
			if ctx.decoded != -1 {
				t.Fatalf("%s cap=%d: decoded = %d, want -1", name, cap, ctx.decoded)
			}
			if outAsm[0] != 0xCC {
				t.Fatalf("%s cap=%d: output written on error path", name, cap)
			}
		}
	}
}

func bench1x(b *testing.B, f func(*decompress1xContext)) {
	rng := rand.New(rand.NewSource(1))
	in := make([]byte, 64)
	rng.Read(in)
	tbl := make([]dEntrySingle, 512)
	tblRaw := unsafe.Slice((*uint16)(unsafe.Pointer(&tbl[0])), 512)
	for i := range tblRaw {
		tblRaw[i] = uint16(i)<<8 | 9
	}
	out := make([]byte, 4096)
	ctx := decompress1xContext{pbr: &bitReaderShifted{in: in}, peekBits: peekBitsValue, out: &out[0], outCap: len(out), tbl: &tbl[0]}
	b.SetBytes(int64(len(out)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Keep the bitreader in the initial synthetic state: off=len(in),
		// value=0, bitsRead=0, so every iteration decodes the full table-driven loop.
		ctx.pbr.in = in
		ctx.pbr.off = uint(len(in))
		ctx.pbr.value = 0
		ctx.pbr.bitsRead = 0
		ctx.decoded = 0
		f(&ctx)
	}
	b.StopTimer()
	if ctx.decoded <= 0 {
		b.Fatalf("benchmark decode produced no output: %d", ctx.decoded)
	}
}

func BenchmarkDecompress1xMainLoopAmd64(b *testing.B) { bench1x(b, decompress1x_main_loop_amd64) }
func BenchmarkDecompress1xMainLoopBmi2(b *testing.B)  { bench1x(b, decompress1x_main_loop_bmi2) }
