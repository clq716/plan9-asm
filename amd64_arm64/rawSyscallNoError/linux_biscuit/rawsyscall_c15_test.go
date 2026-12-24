package syscall

import (
	"runtime"
	std "syscall"
	"testing"
)

// Syscall numbers are architecture specific.
var (
	c15getpid = uintptr(39)  // amd64
	c15getuid = uintptr(102) // amd64 SYS_getuid
)

func init() {
	if runtime.GOARCH == "arm64" {
		c15getpid, c15getuid = 172, 174
	}
}

func TestRawSyscallNoError(t *testing.T) {
	// SYS_getpid takes no arguments and always succeeds, so the no-error
	// fast path must return the real pid in r1.
	want := std.Getpid()
	r1, _ := rawSyscallNoError(c15getpid, 0, 0, 0)
	if int(r1) != want {
		t.Fatalf("rawSyscallNoError(getpid) r1 = %d, want %d", r1, want)
	}
	// SYS_getuid likewise.
	wantUID := std.Getuid()
	r1, _ = rawSyscallNoError(c15getuid, 0, 0, 0)
	if int(r1) != wantUID {
		t.Fatalf("rawSyscallNoError(getuid) r1 = %d, want %d", r1, wantUID)
	}
}

func BenchmarkRawSyscallNoError(b *testing.B) {
	for i := 0; i < b.N; i++ {
		rawSyscallNoError(c15getpid, 0, 0, 0)
	}
}
