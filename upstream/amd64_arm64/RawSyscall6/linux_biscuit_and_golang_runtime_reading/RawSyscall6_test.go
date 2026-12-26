package syscall

import (
	"os"
	"runtime"
	"testing"
)

// Errno mirrors the syscall package errno type.
type Errno uintptr

// Reference: raw syscall(2) wrapper. SYS_getpid returns the pid (39 on
// amd64, 172 on arm64); an invalid syscall number returns a non-zero err.
func TestRawSyscall6(t *testing.T) {
	getpid := uintptr(39)
	if runtime.GOARCH == "arm64" {
		getpid = 172
	}
	r1, _, err := RawSyscall6(getpid, 0, 0, 0, 0, 0, 0)
	if err != 0 {
		t.Fatalf("getpid err = %d, want 0", err)
	}
	if r1 == 0 {
		t.Fatal("getpid returned 0")
	}
	if pid := os.Getpid(); uintptr(pid) != r1 {
		t.Fatalf("RawSyscall6(getpid) = %d, want %d", r1, pid)
	}
	_, _, err2 := RawSyscall6(99999, 0, 0, 0, 0, 0, 0)
	if err2 == 0 {
		t.Fatal("invalid syscall err = 0, want non-zero")
	}
}

func BenchmarkRawSyscall6(b *testing.B) {
	getpid := uintptr(39)
	if runtime.GOARCH == "arm64" {
		getpid = 172
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		RawSyscall6(getpid, 0, 0, 0, 0, 0, 0)
	}
}
