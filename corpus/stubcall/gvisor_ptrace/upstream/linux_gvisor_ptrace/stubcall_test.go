package ptrace

import (
	"context"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

const stubCallChildEnv = "PLAN9_STUBCALL_PROBE_CHILD"
const stubCallPathEnv = "PLAN9_STUBCALL_PROBE_FILE"

// probeStub returns the non-returning machine-code stub matching the real
// caller (gvisor ptrace fork child): it writes the expected marker through the
// pid register (R15 on amd64, R7 on arm64), records that register value at
// [pid+8], and exits the process with exit_group(0) so execution never returns
// to the Go runtime with a clobbered callee-saved register.
func probeStub() []byte {
	switch runtime.GOARCH {
	case "amd64":
		// movq $0x2a, (R15); movq R15, 8(R15); movq $231, AX; xor DI,DI; syscall
		return []byte{
			0x49, 0xC7, 0x07, 0x2A, 0x00, 0x00, 0x00,
			0x4D, 0x89, 0x7F, 0x08,
			0x48, 0xC7, 0xC0, 0xE7, 0x00, 0x00, 0x00,
			0x48, 0x31, 0xFF,
			0x0F, 0x05,
		}
	case "arm64":
		// movz x1,#0x2a; str x1,[x7]; str x7,[x7,#8]; movz x0,#0; movz x8,#94; svc #0
		u32 := []uint32{0xD2800541, 0xF90000E1, 0xF90004E7, 0xD2800000, 0xD2800BC8, 0xD4000001}
		b := make([]byte, 4*len(u32))
		for i, v := range u32 {
			binary.LittleEndian.PutUint32(b[i*4:], v)
		}
		return b
	}
	panic("unsupported arch " + runtime.GOARCH)
}

// retStub is a one-instruction return used only by the benchmark so the call
// can be repeated without exiting the process.
func retStub() []byte {
	switch runtime.GOARCH {
	case "amd64":
		return []byte{0xC3}
	case "arm64":
		b := make([]byte, 4)
		binary.LittleEndian.PutUint32(b, 0xD65F03C0) // ret
		return b
	}
	panic("unsupported arch " + runtime.GOARCH)
}

func runStubCallChild(t *testing.T) {
	path := os.Getenv(stubCallPathEnv)
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		t.Fatalf("open shared probe file: %v", err)
	}
	defer f.Close()
	if err := f.Truncate(4096); err != nil {
		t.Fatalf("truncate shared file: %v", err)
	}
	shared, err := syscall.Mmap(int(f.Fd()), 0, 4096, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	if err != nil {
		t.Fatalf("mmap shared file: %v", err)
	}
	defer syscall.Munmap(shared)
	for i := range shared {
		shared[i] = 0
	}
	code, err := syscall.Mmap(-1, 0, 4096, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANON)
	if err != nil {
		t.Fatalf("mmap code: %v", err)
	}
	bytes := probeStub()
	copy(code, bytes)
	if err := syscall.Mprotect(code, syscall.PROT_READ|syscall.PROT_EXEC); err != nil {
		t.Fatalf("mprotect code: %v", err)
	}
	// Independent validation of the test stand-in before calling the target.
	if uintptr(unsafe.Pointer(&code[0]))+uintptr(len(bytes)) > uintptr(unsafe.Pointer(&code[0]))+4096 {
		t.Fatalf("stub does not fit in its code page")
	}
	for i, want := range bytes {
		if code[i] != want {
			t.Fatalf("stub byte %d = %#x, want %#x", i, code[i], want)
		}
	}
	pidPtr := uintptr(unsafe.Pointer(&shared[0x100]))
	if pidPtr%4096 != 0x100 {
		t.Fatalf("pid pointer %#x is not at mapping offset 0x100", pidPtr)
	}
	if 0x100+16 > len(shared) {
		t.Fatalf("expected writeback range [pid,pid+16) outside shared mapping")
	}
	fmt.Fprintln(os.Stdout, "STUBCALL_STUB_IN_RANGE")
	fmt.Fprintf(os.Stdout, "STUBCALL_CONTRACT_OK arch=%s stub_len=%d pid_off=0x100 writeback_off=0,8\n", runtime.GOARCH, len(bytes))
	fmt.Fprintln(os.Stdout, "STUBCALL_PROBE_READY")
	stubCall(uintptr(unsafe.Pointer(&code[0])), pidPtr)
	// The upstream stub never returns (it ends in INT3/exit); reaching this
	// point means the kernel returned instead of transferring control.
	fmt.Fprintln(os.Stderr, "STUBCALL_ERROR: stubCall returned")
	os.Exit(98)
}

// TestStubCall drives stubCall in a child process (the real caller is a
// gvisor fork child in which the stub never returns). The parent requires the
// child to exit 0 and the shared mapping to contain the marker and pid
// register value written through R15/R7; a crash, timeout or missing writeback
// is reported as a failure.
func TestStubCall(t *testing.T) {
	if os.Getenv(stubCallChildEnv) == "1" {
		runStubCallChild(t)
		return
	}
	f, err := os.CreateTemp(t.TempDir(), "stubcall-probe-")
	if err != nil {
		t.Fatalf("create shared file: %v", err)
	}
	path := f.Name()
	if err := f.Truncate(4096); err != nil {
		t.Fatalf("truncate: %v", err)
	}
	f.Close()
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "-test.run=^TestStubCall$", "-test.v", "-test.count=1")
	cmd.Env = append(os.Environ(), stubCallChildEnv+"=1", stubCallPathEnv+"="+path)
	out, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		t.Fatalf("stubCall child probe timed out:\n%s", out)
	}
	if err != nil {
		t.Fatalf("stubCall child probe failed: %v\n%s", err, out)
	}
	txt := string(out)
	for _, want := range []string{"STUBCALL_STUB_IN_RANGE", "STUBCALL_CONTRACT_OK", "STUBCALL_PROBE_READY"} {
		if !strings.Contains(txt, want) {
			t.Fatalf("stubCall child output missing %q:\n%s", want, txt)
		}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read shared probe file: %v", err)
	}
	if len(data) < 0x110 {
		t.Fatalf("short probe file: %d bytes", len(data))
	}
	marker := binary.LittleEndian.Uint64(data[0x100:0x108])
	if marker != 0x2A {
		t.Fatalf("marker at [pid] = %#x, want 0x2a (stub wrote through the pid register)", marker)
	}
	reg := binary.LittleEndian.Uint64(data[0x108:0x110])
	if reg == 0 || reg&0xfff != 0x100 {
		t.Fatalf("recorded pid register value %#x is not the shared mapping offset 0x100", reg)
	}
	t.Logf("stubCall child ok: marker=%#x pid_reg=%#x output:\n%s", marker, reg, txt)
}

func BenchmarkStubCall(b *testing.B) {
	code, err := syscall.Mmap(-1, 0, 4096, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANON)
	if err != nil {
		b.Fatalf("mmap: %v", err)
	}
	defer syscall.Munmap(code)
	ret := retStub()
	copy(code, ret)
	if err := syscall.Mprotect(code, syscall.PROT_READ|syscall.PROT_EXEC); err != nil {
		b.Fatalf("mprotect: %v", err)
	}
	cp := uintptr(unsafe.Pointer(&code[0]))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		stubCall(cp, 0)
	}
	b.StopTimer()
	for i, want := range ret {
		if code[i] != want {
			b.Fatalf("code byte %d modified by stubCall: %#x want %#x", i, code[i], want)
		}
	}
}
