package amd64

import (
	"encoding/binary"
	"syscall"
	"testing"
	"unsafe"
)

// ripRel is one instruction of the recorder stub: opcode bytes plus an
// optional 4-byte RIP-relative displacement that is patched once the stub has
// been copied to its final address.
type ripRel struct {
	op     []byte
	target uintptr
	disp   bool
}

func mmapRWX(tb testing.TB, size int) []byte {
	tb.Helper()
	fd, err := syscall.Open("/dev/zero", syscall.O_RDWR, 0)
	if err != nil {
		tb.Fatalf("open /dev/zero: %v", err)
	}
	defer syscall.Close(fd)
	region, err := syscall.Mmap(fd, 0, size,
		syscall.PROT_READ|syscall.PROT_WRITE|syscall.PROT_EXEC,
		syscall.MAP_ANON|syscall.MAP_PRIVATE)
	if err != nil {
		tb.Fatalf("mmap RWX: %v", err)
	}
	return region
}

// buildStub copies insns followed by a RET into region[off:] and patches every
// displacement so that it addresses the requested target from the stub's final
// location.
func buildStub(tb testing.TB, region []byte, off int, insns []ripRel) *byte {
	tb.Helper()
	code := make([]byte, 0, len(insns)*7+1)
	type patch struct {
		at     int
		target uintptr
	}
	var patches []patch
	for _, in := range insns {
		if in.disp {
			patches = append(patches, patch{len(code) + len(in.op), in.target})
			code = append(code, in.op...)
			code = append(code, 0, 0, 0, 0)
			continue
		}
		code = append(code, in.op...)
	}
	code = append(code, 0xC3) // RET
	if off+len(code) > len(region) {
		tb.Fatalf("stub of %d bytes does not fit at offset %d", len(code), off)
	}
	copy(region[off:], code)
	base := uintptr(unsafe.Pointer(&region[off]))
	for _, p := range patches {
		end := base + uintptr(p.at) + 4
		binary.LittleEndian.PutUint32(region[off+p.at:], uint32(int32(int64(p.target)-int64(end))))
	}
	return &region[off]
}

// entrypoint jumps to preambleExecutable with the arguments in the registers
// the generated preamble expects. The test maps a recorder stub, lets entrypoint
// jump to it and compares every register with the value that was passed in.
//
//go:noinline
func callEntrypoint(preamble, function *byte, execCtx uintptr, moduleCtx *byte, params *uint64, stackSlice uintptr) {
	entrypoint(preamble, function, execCtx, moduleCtx, params, stackSlice)
}

func TestEntrypointLoadsRegisters(t *testing.T) {
	const slots = 6
	region := mmapRWX(t, 4096)
	defer syscall.Munmap(region)
	rec := unsafe.Slice((*uint64)(unsafe.Pointer(&region[0])), slots)
	for i := range rec {
		rec[i] = 0
	}

	stub := buildStub(t, region, 128, []ripRel{
		{op: []byte{0x48, 0x89, 0x05}, disp: true, target: uintptr(unsafe.Pointer(&rec[0]))}, // AX
		{op: []byte{0x48, 0x89, 0x1D}, disp: true, target: uintptr(unsafe.Pointer(&rec[1]))}, // BX
		{op: []byte{0x4C, 0x89, 0x1D}, disp: true, target: uintptr(unsafe.Pointer(&rec[2]))}, // R11
		{op: []byte{0x4C, 0x89, 0x25}, disp: true, target: uintptr(unsafe.Pointer(&rec[3]))}, // R12
		{op: []byte{0x4C, 0x89, 0x2D}, disp: true, target: uintptr(unsafe.Pointer(&rec[4]))}, // R13
		{op: []byte{0x4C, 0x89, 0x35}, disp: true, target: uintptr(unsafe.Pointer(&rec[5]))}, // R14
	})

	var execCtx [4]uint64
	params := make([]uint64, 4)
	cases := []struct {
		function    *byte
		execCtx     uintptr
		moduleCtx   *byte
		params      *uint64
		stackSlice  uintptr
	}{
		{&region[512], uintptr(unsafe.Pointer(&execCtx[0])), &region[600], &params[0], uintptr(unsafe.Pointer(&params[1]))},
		{&region[700], uintptr(unsafe.Pointer(&params[2])), &region[800], &params[3], 0xdeadbeef},
	}
	names := []string{"AX", "BX", "R11", "R12", "R13", "R14"}

	for i, c := range cases {
		for j := range rec {
			rec[j] = 0
		}
		callEntrypoint(stub, c.function, c.execCtx, c.moduleCtx, c.params, c.stackSlice)

		want := []uintptr{
			c.execCtx,                          // AX: executionContextPtr
			uintptr(unsafe.Pointer(c.moduleCtx)), // BX: moduleContextPtr
			uintptr(unsafe.Pointer(stub)),      // R11: preambleExecutable
			uintptr(unsafe.Pointer(c.params)),  // R12: paramResultSlicePtr
			c.stackSlice,                       // R13: goAllocatedStackSlicePtr
			uintptr(unsafe.Pointer(c.function)), // R14: functionExecutable
		}
		for j, w := range want {
			if got := uintptr(rec[j]); got != w {
				t.Fatalf("case %d: %s = %#x, want %#x", i, names[j], got, w)
			}
		}
	}
}

func BenchmarkEntrypoint(b *testing.B) {
	region := mmapRWX(b, 4096)
	defer syscall.Munmap(region)
	rec := unsafe.Slice((*uint64)(unsafe.Pointer(&region[0])), 6)
	stub := buildStub(b, region, 128, []ripRel{
		{op: []byte{0x48, 0x89, 0x05}, disp: true, target: uintptr(unsafe.Pointer(&rec[0]))},
		{op: []byte{0x48, 0x89, 0x1D}, disp: true, target: uintptr(unsafe.Pointer(&rec[1]))},
		{op: []byte{0x4C, 0x89, 0x1D}, disp: true, target: uintptr(unsafe.Pointer(&rec[2]))},
		{op: []byte{0x4C, 0x89, 0x25}, disp: true, target: uintptr(unsafe.Pointer(&rec[3]))},
		{op: []byte{0x4C, 0x89, 0x2D}, disp: true, target: uintptr(unsafe.Pointer(&rec[4]))},
		{op: []byte{0x4C, 0x89, 0x35}, disp: true, target: uintptr(unsafe.Pointer(&rec[5]))},
	})
	var execCtx [4]uint64
	params := make([]uint64, 4)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		entrypoint(stub, &region[512], uintptr(unsafe.Pointer(&execCtx[0])), &region[600], &params[0], uintptr(unsafe.Pointer(&params[1])))
	}
}
