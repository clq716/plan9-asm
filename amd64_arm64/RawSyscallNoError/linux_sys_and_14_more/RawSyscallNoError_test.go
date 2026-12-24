package unix

import (
	"os"
	"runtime"
	"testing"
)

// Reference: raw syscall without errno conversion. SYS_getpid returns the
// pid (39 on amd64, 172 on arm64).
func getpidTrap() uintptr {
	if runtime.GOARCH == "arm64" {
		return 172
	}
	return 39
}

func TestRawSyscallNoError(t *testing.T) {
	r1, r2 := RawSyscallNoError(getpidTrap(), 0, 0, 0)
	if r1 == 0 {
		t.Fatal("getpid returned 0")
	}
	if pid := os.Getpid(); uintptr(pid) != r1 {
		t.Fatalf("RawSyscallNoError(getpid) r1 = %d, want %d", r1, pid)
	}
	_ = r2
}

func BenchmarkRawSyscallNoError(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		RawSyscallNoError(getpidTrap(), 0, 0, 0)
	}
}
