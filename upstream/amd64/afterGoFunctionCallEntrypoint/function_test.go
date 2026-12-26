package amd64

import (
	"context"
	"encoding/binary"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

const afterGoChildEnv = "PLAN9_AFTERGO_PROBE_CHILD"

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

type stubPatch struct {
	at     int
	target uintptr
}

// buildStub copies insns followed by a RET into region[off:] and patches every
// displacement so that it addresses the requested target from the stub's final
// location. Every target and the stub itself are verified to lie in region, and
// each patched displacement is decoded back to its expected target.
func buildStub(tb testing.TB, region []byte, off int, insns []ripRel) (*byte, []stubPatch) {
	tb.Helper()
	base := uintptr(unsafe.Pointer(&region[0]))
	code := make([]byte, 0, len(insns)*7+1)
	var patches []stubPatch
	for _, in := range insns {
		if in.disp {
			patches = append(patches, stubPatch{len(code) + len(in.op), in.target})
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
	for _, p := range patches {
		if p.target < base || p.target >= base+uintptr(len(region)) {
			tb.Fatalf("stub target %#x outside mapped region [%#x,%#x)", p.target, base, base+uintptr(len(region)))
		}
	}
	copy(region[off:], code)
	stub := &region[off]
	stubAddr := uintptr(unsafe.Pointer(stub))
	if stubAddr != base+uintptr(off) || stubAddr < base || stubAddr+uintptr(len(code)) > base+uintptr(len(region)) {
		tb.Fatalf("stub address %#x outside its mapped region [%#x,%#x)", stubAddr, base, base+uintptr(len(region)))
	}
	for _, p := range patches {
		end := base + uintptr(off+p.at) + 4
		binary.LittleEndian.PutUint32(region[off+p.at:], uint32(int32(int64(p.target)-int64(end))))
		disp := int32(binary.LittleEndian.Uint32(region[off+p.at:]))
		if got := uintptr(int64(end) + int64(disp)); got != p.target {
			tb.Fatalf("stub rip-relative patch at %d resolves to %#x, want %#x", off+p.at, got, p.target)
		}
	}
	return stub, patches
}

// callAfterGo invokes the target from a fixed call site so the saved return
// address in the execution context can be identified by function name.
//
//go:noinline
func callAfterGo(executable *byte, ctx []uint64, sp, fp uintptr) {
	afterGoFunctionCallEntrypoint(executable, uintptr(unsafe.Pointer(&ctx[0])), sp, fp)
}

const afterGoRegionSize = 8192

// afterGoStubInsns records the switched BP/SP, reads the return address from the
// saved SP and restores the Go frame, mirroring the wasm epilogue's
// restoreOriginalRSPRBP + RET.
func afterGoStubInsns(rec, ctx unsafe.Pointer) []ripRel {
	rec0 := uintptr(rec)
	rec1 := rec0 + 8
	rec2 := rec0 + 16
	ctx2 := uintptr(ctx) + 16
	ctx3 := uintptr(ctx) + 24
	return []ripRel{
		{op: []byte{0x48, 0x89, 0x2D}, disp: true, target: rec0}, // mov BP -> rec[0]
		{op: []byte{0x48, 0x89, 0x25}, disp: true, target: rec1}, // mov SP -> rec[1]
		{op: []byte{0x48, 0x8B, 0x05}, disp: true, target: ctx3}, // RAX = saved SP
		{op: []byte{0x48, 0x8B, 0x00}},                           // RAX = *(saved SP)
		{op: []byte{0x48, 0x89, 0x05}, disp: true, target: rec2}, // rec[2] = return address
		{op: []byte{0x48, 0x8B, 0x25}, disp: true, target: ctx3}, // restore SP
		{op: []byte{0x48, 0x8B, 0x2D}, disp: true, target: ctx2}, // restore BP
	}
}

// runAfterGoProbe performs the frame-switch probe in the current process and
// reports structured evidence lines; any failure is reported with t.Errorf so
// the child process exits non-zero and the parent propagates it.
func runAfterGoProbe(t *testing.T) {
	region := mmapRWX(t, afterGoRegionSize)
	defer syscall.Munmap(region)
	base := uintptr(unsafe.Pointer(&region[0]))
	rec := unsafe.Slice((*uint64)(unsafe.Pointer(&region[0])), 3)
	for i := range rec {
		rec[i] = 0
	}
	// Execution context and stack live in the same mapping as the stub so the
	// stub's RIP-relative instructions can address them.
	ctx := unsafe.Slice((*uint64)(unsafe.Pointer(&region[512])), 8)
	for i := range ctx {
		ctx[i] = 0xdeadbeefdeadbeef
	}
	fakeStack := region[4096:]
	stackPointer := uintptr(unsafe.Pointer(&fakeStack[len(fakeStack)-64]))
	framePointer := uintptr(unsafe.Pointer(&fakeStack[len(fakeStack)-128]))
	if stackPointer <= base || stackPointer >= base+afterGoRegionSize ||
		framePointer <= base || framePointer >= base+afterGoRegionSize {
		t.Fatalf("stack/frame pointers outside mapped stack region: sp=%#x fp=%#x region=[%#x,%#x)", stackPointer, framePointer, base, base+afterGoRegionSize)
	}
	if stackPointer%8 != 0 || framePointer%8 != 0 {
		t.Fatalf("arguments not 8-byte aligned: sp=%#x fp=%#x", stackPointer, framePointer)
	}

	stub, patches := buildStub(t, region, 256, afterGoStubInsns(unsafe.Pointer(&rec[0]), unsafe.Pointer(&ctx[0])))
	if len(patches) != 6 {
		t.Fatalf("stub has %d rip-relative references, want 6", len(patches))
	}
	stubAddr := uintptr(unsafe.Pointer(stub))
	if stubAddr < base || stubAddr >= base+afterGoRegionSize {
		t.Fatalf("stub address %#x not in mapped region", stubAddr)
	}

	callAfterGo(stub, ctx, stackPointer, framePointer)

	if got := uintptr(rec[0]); got != framePointer {
		t.Errorf("BP inside executable = %#x, want framePointer %#x", got, framePointer)
	} else {
		t.Logf("AFTERGO_BP_MATCH bp=%#x", got)
	}
	if got := uintptr(rec[1]); got != stackPointer {
		t.Errorf("SP inside executable = %#x, want stackPointer %#x", got, stackPointer)
	} else {
		t.Logf("AFTERGO_SP_MATCH sp=%#x", got)
	}
	if ctx[2] == 0xdeadbeefdeadbeef || ctx[3] == 0xdeadbeefdeadbeef {
		t.Errorf("execution context offsets 16/24 not written: %#x %#x", ctx[2], ctx[3])
	} else if ctx[2]%8 != 0 || ctx[3]%8 != 0 {
		t.Errorf("saved BP %#x / SP %#x not 8-byte aligned", ctx[2], ctx[3])
	} else if ctx[2] == uint64(framePointer) || ctx[3] == uint64(stackPointer) {
		t.Errorf("saved BP/SP equal the arguments that replaced them: %#x %#x", ctx[2], ctx[3])
	} else if diff := int64(ctx[3]) - int64(ctx[2]); diff < -1<<20 || diff > 1<<20 {
		t.Errorf("saved BP %#x and SP %#x not in the same stack frame", ctx[2], ctx[3])
	} else {
		t.Logf("AFTERGO_CTX_WRITTEN saved_bp=%#x saved_sp=%#x", ctx[2], ctx[3])
	}
	fn := runtime.FuncForPC(uintptr(rec[2]))
	if fn == nil || !strings.HasSuffix(fn.Name(), ".callAfterGo") {
		t.Errorf("word at saved SP %#x is %#x (func=%v), want return address in callAfterGo", ctx[3], rec[2], fn)
	} else {
		t.Logf("AFTERGO_RET_IN_CALLER ret=%#x func=%s", rec[2], fn.Name())
	}
	if !t.Failed() {
		t.Logf("AFTERGO_PROBE_OK")
	}
}

func TestAfterGoFunctionCallEntrypointSwitchesFrame(t *testing.T) {
	if os.Getenv(afterGoChildEnv) == "1" {
		runAfterGoProbe(t)
		return
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "-test.run=^TestAfterGoFunctionCallEntrypointSwitchesFrame$", "-test.v", "-test.count=1")
	cmd.Env = append(os.Environ(), afterGoChildEnv+"=1")
	out, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		t.Fatalf("afterGo child probe timed out after 30s:\n%s", out)
	}
	if err != nil {
		t.Fatalf("afterGo child probe failed: %v\n%s", err, out)
	}
	txt := string(out)
	for _, want := range []string{
		"AFTERGO_PROBE_OK", "AFTERGO_BP_MATCH", "AFTERGO_SP_MATCH",
		"AFTERGO_CTX_WRITTEN", "AFTERGO_RET_IN_CALLER",
	} {
		if !strings.Contains(txt, want) {
			t.Fatalf("afterGo child output missing %q:\n%s", want, txt)
		}
	}
	t.Logf("afterGo child probe passed:\n%s", txt)
}

func BenchmarkAfterGoFunctionCallEntrypoint(b *testing.B) {
	region := mmapRWX(b, afterGoRegionSize)
	defer syscall.Munmap(region)
	rec := unsafe.Slice((*uint64)(unsafe.Pointer(&region[0])), 3)
	ctx := unsafe.Slice((*uint64)(unsafe.Pointer(&region[512])), 8)
	fakeStack := region[4096:]
	stackPointer := uintptr(unsafe.Pointer(&fakeStack[len(fakeStack)-64]))
	framePointer := uintptr(unsafe.Pointer(&fakeStack[len(fakeStack)-128]))
	stub, _ := buildStub(b, region, 256, afterGoStubInsns(unsafe.Pointer(&rec[0]), unsafe.Pointer(&ctx[0])))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		afterGoFunctionCallEntrypoint(stub, uintptr(unsafe.Pointer(&ctx[0])), stackPointer, framePointer)
	}
	b.StopTimer()
	if uintptr(rec[0]) != framePointer || uintptr(rec[1]) != stackPointer {
		b.Fatalf("benchmark final stub state wrong: rec=%v want sp=%#x fp=%#x", rec, stackPointer, framePointer)
	}
}
