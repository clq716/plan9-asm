package huff0

import (
	"encoding/binary"
	"math/rand"
	"testing"
	"unsafe"
)

// Mirror type definitions from upstream huatuo vendor klauspost/compress/huff0
// decompress_amd64.go / bitreader.go.
type bitReaderShifted struct {
	in       []byte
	off      uint
	value    uint64
	bitsRead uint8
}

type dEntrySingle struct {
	entry uint16
}

type decompress4xContext struct {
	pbr      *[4]bitReaderShifted
	peekBits uint8
	out      *byte
	dstEvery int
	tbl      *dEntrySingle
	decoded  int
	limit    *byte
}

func TestDecompress4xLayout(t *testing.T) {
	if unsafe.Sizeof(bitReaderShifted{}) != 48 {
		t.Fatalf("bitReaderShifted size = %d, want 48", unsafe.Sizeof(bitReaderShifted{}))
	}
	if unsafe.Offsetof(decompress4xContext{}.peekBits) != 8 ||
		unsafe.Offsetof(decompress4xContext{}.out) != 16 ||
		unsafe.Offsetof(decompress4xContext{}.dstEvery) != 24 ||
		unsafe.Offsetof(decompress4xContext{}.tbl) != 32 ||
		unsafe.Offsetof(decompress4xContext{}.decoded) != 40 ||
		unsafe.Offsetof(decompress4xContext{}.limit) != 48 {
		t.Fatalf("decompress4xContext offsets mismatch: size=%d", unsafe.Sizeof(decompress4xContext{}))
	}
}

const (
	tableLog      = 9
	peekBitsValue = uint8((64 - tableLog) & 63) // 55 for the 512-entry table
)

// mirror4x mirrors decompress4x_main_loop_amd64 bit for bit: per iteration the
// limit check and each bitreader's fill (when bitsRead > 32, or off < 4 after
// the fill) set the exhausted flag; two symbols per reader are decoded with
// table index value>>peekBits and written at bx+i*dstEvery; bx advances by 2
// and the loop continues while exhausted==0; decoded = bx<<2.
func mirror4x(brs *[4]bitReaderShifted, peek uint8, out []byte, dstEvery int, tbl []uint16, limitIdx int) int {
	bx := 0
	for {
		exhausted := 0
		if bx >= limitIdx {
			exhausted = 1
		}
		for i := 0; i < 4; i++ {
			br := &brs[i]
			if br.bitsRead > 32 {
				low := binary.LittleEndian.Uint32(br.in[br.off-4:])
				br.value |= uint64(low) << ((br.bitsRead - 32) & 63)
				br.bitsRead -= 32
				br.off -= 4
				if br.off < 4 {
					exhausted++
				}
			}
			var acc [2]byte
			for k := 0; k < 2; k++ {
				idx := uint16(br.value >> (peek & 63))
				v := tbl[idx]
				acc[k] = uint8(v >> 8)
				nb := uint8(v)
				br.bitsRead += nb
				br.value <<= nb & 63
			}
			out[bx+i*dstEvery] = acc[0]
			out[bx+i*dstEvery+1] = acc[1]
		}
		bx += 2
		if exhausted != 0 {
			break
		}
	}
	return bx << 2
}

func TestDecompress4xMainLoopAmd64(t *testing.T) {
	rng := rand.New(rand.NewSource(2837213))
	for iter := 0; iter < 64; iter++ {
		var brsAsm, brsRef [4]bitReaderShifted
		for i := 0; i < 4; i++ {
			in := make([]byte, 64)
			rng.Read(in)
			st := bitReaderShifted{in: in, off: uint(len(in)), value: rng.Uint64(), bitsRead: uint8(rng.Intn(64))}
			brsAsm[i] = st
			brsRef[i] = st
		}
		tbl := make([]dEntrySingle, 512)
		tblRaw := unsafe.Slice((*uint16)(unsafe.Pointer(&tbl[0])), 512)
		for i := range tblRaw {
			tblRaw[i] = uint16(rng.Intn(256))<<8 | uint16(1+rng.Intn(9))
		}
		const dstEvery = 64
		outAsm := make([]byte, 4*dstEvery)
		outRef := make([]byte, 4*dstEvery)
		for i := range outAsm {
			outAsm[i] = 0xCC
			outRef[i] = 0xCC
		}
		ctx := decompress4xContext{
			pbr:      &brsAsm,
			peekBits: peekBitsValue,
			out:      &outAsm[0],
			dstEvery: dstEvery,
			tbl:      &tbl[0],
			limit:    &outAsm[dstEvery-4],
		}
		decompress4x_main_loop_amd64(&ctx)
		want := mirror4x(&brsRef, peekBitsValue, outRef, dstEvery, tblRaw, dstEvery-4)
		if ctx.decoded != want {
			t.Fatalf("iter %d: decoded = %d, want %d", iter, ctx.decoded, want)
		}
		for i := 0; i < 4; i++ {
			if brsAsm[i].off != brsRef[i].off || brsAsm[i].value != brsRef[i].value || brsAsm[i].bitsRead != brsRef[i].bitsRead {
				t.Fatalf("iter %d br%d state mismatch: got (off=%d val=%#x br=%d) want (off=%d val=%#x br=%d)",
					iter, i, brsAsm[i].off, brsAsm[i].value, brsAsm[i].bitsRead,
					brsRef[i].off, brsRef[i].value, brsRef[i].bitsRead)
			}
		}
		for i := range outAsm {
			if outAsm[i] != outRef[i] {
				t.Fatalf("iter %d out[%d]: got %#x want %#x", iter, i, outAsm[i], outRef[i])
			}
		}
	}
}

func BenchmarkDecompress4xMainLoopAmd64(b *testing.B) {
	rng := rand.New(rand.NewSource(1))
	var brs [4]bitReaderShifted
	ins := make([][]byte, 4)
	for i := 0; i < 4; i++ {
		ins[i] = make([]byte, 64)
		rng.Read(ins[i])
		brs[i] = bitReaderShifted{in: ins[i], off: uint(len(ins[i])), bitsRead: 0}
	}
	tbl := make([]dEntrySingle, 512)
	tblRaw := unsafe.Slice((*uint16)(unsafe.Pointer(&tbl[0])), 512)
	for i := range tblRaw {
		tblRaw[i] = uint16(i)<<8 | 9
	}
	const dstEvery = 64
	out := make([]byte, 4*dstEvery)
	ctx := decompress4xContext{pbr: &brs, peekBits: peekBitsValue, out: &out[0], dstEvery: dstEvery, tbl: &tbl[0], limit: &out[dstEvery-4]}
	b.SetBytes(int64(len(out)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for j := 0; j < 4; j++ {
			brs[j].off = uint(len(ins[j]))
			brs[j].value = 0
			brs[j].bitsRead = 0
		}
		ctx.decoded = 0
		decompress4x_main_loop_amd64(&ctx)
	}
	b.StopTimer()
	if ctx.decoded <= 0 {
		b.Fatalf("benchmark produced no output: %d", ctx.decoded)
	}
}
