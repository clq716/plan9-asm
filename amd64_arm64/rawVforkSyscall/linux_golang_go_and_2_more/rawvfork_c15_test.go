package syscall

import (
	"runtime"
	std "syscall"
	"testing"
)

// Errno mirrors the upstream type referenced by the interface signature.
type Errno = std.Errno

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

func TestRawVforkSyscall(t *testing.T) {
	// Call the vfork-style trampoline with SYS_getpid: the stack pop/push
	// around the syscall is a no-op for plain syscalls, so r1 must be the
	// real pid and err must be 0.
	want := std.Getpid()
	r1, err := rawVforkSyscall(c15getpid, 0, 0, 0)
	if uintptr(r1) != uintptr(want) {
		t.Fatalf("rawVforkSyscall(getpid) r1 = %d, want %d", r1, want)
	}
	if err != 0 {
		t.Fatalf("rawVforkSyscall(getpid) err = %v, want 0", err)
	}
	// SYS_getuid takes no arguments either.
	wantUID := std.Getuid()
	r1, err = rawVforkSyscall(c15getuid, 0, 0, 0)
	if int(r1) != wantUID || err != 0 {
		t.Fatalf("rawVforkSyscall(getuid) = (%d, %v), want (%d, 0)", r1, err, wantUID)
	}
}

func BenchmarkRawVforkSyscall(b *testing.B) {
	for i := 0; i < b.N; i++ {
		rawVforkSyscall(c15getpid, 0, 0, 0)
	}
}
