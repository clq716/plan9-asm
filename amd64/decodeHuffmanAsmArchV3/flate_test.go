//go:build amd64 && !noasmtest

package flate

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"unsafe"
)

const (
	wantSizeofInflate     = 28168
	wantInputOffset       = 0
	wantBitsOffset        = 24
	wantBitsLenOffset     = 32
	wantCopyLenOffset     = 44
	wantCopyDistOffset    = 48
	wantLitLenTableOffset = 52
	wantDistTableOffset   = 18964
)

type flateMeta struct {
	SizeofInflate    int    `json:"sizeof_inflate"`
	WrittenBefore    int    `json:"written_before"`
	WrittenAfter     int    `json:"written_after"`
	Errno            int    `json:"errno"`
	OutputFullLen    int    `json:"output_full_len"`
	InputLenBefore   int    `json:"input_len_before"`
	InputLenAfter    int    `json:"input_len_after"`
	BitsBefore       uint64 `json:"bits_before"`
	BitsLenBefore    int32  `json:"bits_len_before"`
	BitsAfter        uint64 `json:"bits_after"`
	BitsLenAfter     int32  `json:"bits_len_after"`
	PhaseAfter       int32  `json:"phase_after"`
	Bfinal           uint32 `json:"bfinal"`
	OverflowLits     int32  `json:"overflow_lits"`
	OverflowLen      int32  `json:"overflow_len"`
	CopyOverflowLen  int32  `json:"copy_overflow_len"`
	CopyOverflowDist int32  `json:"copy_overflow_dist"`
}

type flateFixture struct {
	Name      string
	Meta      flateMeta
	State     []byte
	Input     []byte
	Prefix    []byte
	Plain     []byte
	WantAfter []byte
}

var sinkFlate byte

func checkFlateLayout(t testingTB) {
	t.Helper()
	if unsafe.Sizeof(inflate{}) != wantSizeofInflate {
		t.Fatalf("sizeof inflate = %d, want %d", unsafe.Sizeof(inflate{}), wantSizeofInflate)
	}
	if unsafe.Sizeof(largeHuffCodeTable{}) != 18912 {
		t.Fatalf("sizeof largeHuffCodeTable = %d, want 18912", unsafe.Sizeof(largeHuffCodeTable{}))
	}
	if unsafe.Sizeof(smallHuffCodeTable{}) != 2208 {
		t.Fatalf("sizeof smallHuffCodeTable = %d, want 2208", unsafe.Sizeof(smallHuffCodeTable{}))
	}
	if unsafe.Sizeof(rfc1951Tables{}) != 192 {
		t.Fatalf("sizeof rfc1951Tables = %d, want 192", unsafe.Sizeof(rfc1951Tables{}))
	}
	checks := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"inflate.input", unsafe.Offsetof(inflate{}.input), wantInputOffset},
		{"inflate.bits", unsafe.Offsetof(inflate{}.bits), wantBitsOffset},
		{"inflate.bitsLen", unsafe.Offsetof(inflate{}.bitsLen), wantBitsLenOffset},
		{"inflate.writeOverflowLits", unsafe.Offsetof(inflate{}.writeOverflowLits), 36},
		{"inflate.writeOverflowLen", unsafe.Offsetof(inflate{}.writeOverflowLen), 40},
		{"inflate.copyOverflowLength", unsafe.Offsetof(inflate{}.copyOverflowLength), wantCopyLenOffset},
		{"inflate.copyOverflowDistance", unsafe.Offsetof(inflate{}.copyOverflowDistance), wantCopyDistOffset},
		{"inflate.litLenTable", unsafe.Offsetof(inflate{}.litLenTable), wantLitLenTableOffset},
		{"inflate.distTable", unsafe.Offsetof(inflate{}.distTable), wantDistTableOffset},
		{"rfc1951Tables.DistStart", unsafe.Offsetof(rfc1951Tables{}.DistStart), 32},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Fatalf("offsetof %s = %d, want %d", c.name, c.got, c.want)
		}
	}
}

func loadFlateFixture(t testingTB, name string) *flateFixture {
	t.Helper()
	dir := filepath.Join("testdata", name)
	fx := &flateFixture{Name: name}
	read := func(fn string) []byte {
		b, err := os.ReadFile(filepath.Join(dir, fn))
		if err != nil {
			t.Fatalf("read %s/%s: %v", name, fn, err)
		}
		return b
	}
	if err := json.Unmarshal(read("meta.json"), &fx.Meta); err != nil {
		t.Fatalf("parse meta: %v", err)
	}
	if fx.Meta.SizeofInflate != wantSizeofInflate {
		t.Fatalf("fixture sizeof_inflate=%d, want %d", fx.Meta.SizeofInflate, wantSizeofInflate)
	}
	fx.State = read("state_before.bin")
	if len(fx.State) != wantSizeofInflate {
		t.Fatalf("state_before.bin len=%d, want %d", len(fx.State), wantSizeofInflate)
	}
	fx.Input = read("input.bin")
	fx.Prefix = read("output_prefix.bin")
	fx.Plain = read("plain.bin")
	fx.WantAfter = read("output_full_after.bin")
	if len(fx.Prefix) != fx.Meta.WrittenBefore {
		t.Fatalf("prefix len=%d, want written_before=%d", len(fx.Prefix), fx.Meta.WrittenBefore)
	}
	if len(fx.WantAfter) != fx.Meta.OutputFullLen {
		t.Fatalf("want after len=%d, want output_full_len=%d", len(fx.WantAfter), fx.Meta.OutputFullLen)
	}
	if len(fx.Input) != fx.Meta.InputLenBefore {
		t.Fatalf("input len=%d, want input_len_before=%d", len(fx.Input), fx.Meta.InputLenBefore)
	}
	return fx
}

type testingTB interface {
	Helper()
	Fatalf(format string, args ...any)
}

// restoreInflate reconstructs the serialized inflate state and installs the
// fixture input slice (the serialized state has its slice header zeroed).
func restoreInflate(t testingTB, fx *flateFixture) *inflate {
	t.Helper()
	var st inflate
	base := uintptr(unsafe.Pointer(&st))
	for i, b := range fx.State {
		*(*byte)(unsafe.Pointer(base + uintptr(i))) = b
	}
	in := append([]byte(nil), fx.Input...)
	st.input = in
	if st.bits != fx.Meta.BitsBefore || st.bitsLen != fx.Meta.BitsLenBefore || len(st.input) != fx.Meta.InputLenBefore {
		t.Fatalf("restored state mismatch: bits=%d/%d bitsLen=%d/%d inputLen=%d/%d",
			st.bits, fx.Meta.BitsBefore, st.bitsLen, fx.Meta.BitsLenBefore, len(st.input), fx.Meta.InputLenBefore)
	}
	return &st
}

func testFlateKernel(t *testing.T, tag string, name string) {
	t.Helper()
	checkFlateLayout(t)
	fx := loadFlateFixture(t, name)
	st := restoreInflate(t, fx)
	out := make([]byte, fx.Meta.OutputFullLen)
	copy(out, fx.Prefix)
	written, errno := decodeHuffmanAsmArchV3(st, out[:len(out)-outBufferSlop], fx.Meta.WrittenBefore)
	if written != fx.Meta.WrittenAfter || errno != fx.Meta.Errno {
		t.Fatalf("%s/%s: got written=%d errno=%d, want written=%d errno=%d",
			tag, name, written, errno, fx.Meta.WrittenAfter, fx.Meta.Errno)
	}
	if written <= fx.Meta.WrittenBefore && fx.Meta.Errno == 0 {
		t.Fatalf("%s/%s: kernel wrote nothing", tag, name)
	}
	if !bytes.Equal(out, fx.WantAfter) {
		for j := range out {
			if out[j] != fx.WantAfter[j] {
				t.Fatalf("%s/%s: output buffer differs at %d: %#x want %#x", tag, name, j, out[j], fx.WantAfter[j])
			}
		}
	}
	// Independent oracle: decoded bytes are the matching plaintext prefix.
	if !bytes.Equal(out[fx.Meta.WrittenBefore:written], fx.Plain[fx.Meta.WrittenBefore:written]) {
		t.Fatalf("%s/%s: decoded bytes differ from plaintext", tag, name)
	}
	// The caller's input consumption and bit-reader state.
	if len(st.input) != fx.Meta.InputLenAfter {
		t.Fatalf("%s/%s: input remaining=%d, want %d", tag, name, len(st.input), fx.Meta.InputLenAfter)
	}
	wantRemain := fx.Input[len(fx.Input)-fx.Meta.InputLenAfter:]
	if !bytes.Equal(st.input, wantRemain) {
		t.Fatalf("%s/%s: remaining input is not the expected trailing bytes", tag, name)
	}
	if st.bits != fx.Meta.BitsAfter || st.bitsLen != fx.Meta.BitsLenAfter {
		t.Fatalf("%s/%s: bits=%d bitsLen=%d, want bits=%d bitsLen=%d",
			tag, name, st.bits, st.bitsLen, fx.Meta.BitsAfter, fx.Meta.BitsLenAfter)
	}
	if int32(st.phase) != fx.Meta.PhaseAfter || st.bfinal != fx.Meta.Bfinal {
		t.Fatalf("%s/%s: phase=%d bfinal=%d, want %d/%d", tag, name, st.phase, st.bfinal, fx.Meta.PhaseAfter, fx.Meta.Bfinal)
	}
	if st.writeOverflowLits != fx.Meta.OverflowLits || st.writeOverflowLen != fx.Meta.OverflowLen ||
		st.copyOverflowLength != fx.Meta.CopyOverflowLen || st.copyOverflowDistance != fx.Meta.CopyOverflowDist {
		t.Fatalf("%s/%s: overflow fields differ: %d %d %d %d", tag, name,
			st.writeOverflowLits, st.writeOverflowLen, st.copyOverflowLength, st.copyOverflowDistance)
	}
	sinkFlate = out[0]
}

func TestDecodeHuffmanAsmArchV3(t *testing.T) {
	// Complete block within the caller's input window: errno 0, full output.
	testFlateKernel(t, "decodeHuffmanAsmArchV3", "text4096trail")
	// Block truncated by the caller's 8-byte input window: errno 1
	// (errorNoEndInput) and partial output, matching the fastgo caller.
	testFlateKernel(t, "decodeHuffmanAsmArchV3", "mixed6000")
}

func TestDecodeHuffmanAsmArchV3Boundaries(t *testing.T) {
	checkFlateLayout(t)
	fx := loadFlateFixture(t, "text4096trail")

	// Output overflow: caller provides a small output slice; kernel must stop
	// with errorNoOutOverflow (2) and only emit a plaintext prefix.
	{
		st := restoreInflate(t, fx)
		const smallOut = 64
		backing := make([]byte, smallOut+outBufferSlop+1024)
		written, errno := decodeHuffmanAsmArchV3(st, backing[:smallOut], 0)
		if errno != 2 {
			t.Fatalf("output-overflow boundary: errno=%d, want 2", errno)
		}
		// The kernel may finish the symbol batch past the passed slice end;
		// callers always reserve outBufferSlop (274) bytes for that.
		if written <= 0 || written > smallOut+outBufferSlop {
			t.Fatalf("output-overflow boundary: written=%d, want (0,%d]", written, smallOut+outBufferSlop)
		}
		if !bytes.Equal(backing[:written], fx.Plain[:written]) {
			t.Fatalf("output-overflow boundary: output prefix differs from plaintext")
		}
	}

	// Input truncation: fewer than the original input bytes left -> kernel
	// stops with errorNoEndInput (1), partial output matches plaintext prefix.
	{
		fxt := loadFlateFixture(t, "text4096trail")
		st := restoreInflate(t, fx)
		_ = fxt
		const keep = 40
		st.input = st.input[:keep]
		out := make([]byte, fx.Meta.OutputFullLen)
		written, errno := decodeHuffmanAsmArchV3(st, out[:len(out)-outBufferSlop], 0)
		if errno != 1 {
			t.Fatalf("input-truncation boundary: errno=%d, want 1", errno)
		}
		if written <= 0 || written > len(fx.Plain) {
			t.Fatalf("input-truncation boundary: written=%d", written)
		}
		if !bytes.Equal(out[:written], fx.Plain[:written]) {
			t.Fatalf("input-truncation boundary: output prefix differs from plaintext")
		}
		if len(st.input) > keep {
			t.Fatalf("input-truncation boundary: input slice grew to %d", len(st.input))
		}
	}

	// Invalid symbol: zeroed literal/length table triggers errno -2 without
	// writing output.
	{
		st := restoreInflate(t, fx)
		st.litLenTable = largeHuffCodeTable{}
		out := make([]byte, fx.Meta.OutputFullLen)
		for i := range out {
			out[i] = 0x5a
		}
		written, errno := decodeHuffmanAsmArchV3(st, out[:len(out)-outBufferSlop], 0)
		if errno != -2 {
			t.Fatalf("invalid-symbol boundary: errno=%d, want -2", errno)
		}
		if written != 0 {
			t.Fatalf("invalid-symbol boundary: written=%d, want 0", written)
		}
		for i, v := range out {
			if v != 0x5a {
				t.Fatalf("invalid-symbol boundary: output modified at %d", i)
			}
		}
	}
}

func BenchmarkDecodeHuffmanAsmArchV3(b *testing.B) {
	checkFlateLayout(b)
	fx := loadFlateFixture(b, "text4096trail")
	tmpl := restoreInflate(b, fx)
	const batch = 128
	pool := make([]inflate, batch)
	for i := range pool {
		pool[i] = *tmpl
	}
	inputBuf := append([]byte(nil), fx.Input...)
	out := make([]byte, fx.Meta.OutputFullLen)
	copy(out, fx.Prefix)
	baseBits, baseBitsLen := tmpl.bits, tmpl.bitsLen
	reset := func(n int) {
		for i := 0; i < n; i++ {
			st := &pool[i]
			st.input = inputBuf
			st.bits = baseBits
			st.bitsLen = baseBitsLen
			st.writeOverflowLits = tmpl.writeOverflowLits
			st.writeOverflowLen = tmpl.writeOverflowLen
			st.copyOverflowLength = tmpl.copyOverflowLength
			st.copyOverflowDistance = tmpl.copyOverflowDistance
		}
	}
	reset(batch)
	b.SetBytes(int64(len(fx.Plain)))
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
			decodeHuffmanAsmArchV3(&pool[i], out[:len(out)-outBufferSlop], fx.Meta.WrittenBefore)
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
		if len(pool[i].input) != fx.Meta.InputLenAfter {
			b.Fatalf("input remaining=%d want %d", len(pool[i].input), fx.Meta.InputLenAfter)
		}
	}
	if !bytes.Equal(out[:fx.Meta.WrittenAfter], fx.WantAfter[:fx.Meta.WrittenAfter]) ||
		!bytes.Equal(out[fx.Meta.WrittenBefore:fx.Meta.WrittenAfter], fx.Plain[fx.Meta.WrittenBefore:fx.Meta.WrittenAfter]) {
		b.Fatalf("output differs from expected")
	}
	sinkFlate = out[0]
}
