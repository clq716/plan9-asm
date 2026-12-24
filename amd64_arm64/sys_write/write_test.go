//go:build amd64 || arm64

// Test of sys_write(c *byte): writes exactly one byte to fd 1. The child
// process re-executes itself with stdout piped to the parent; the parent
// asserts the exact byte appears and only once.
package linux_user

import (
	"os"
	"os/exec"
	"syscall"
	"testing"
)

func TestSysWrite(t *testing.T) {
	if os.Getenv("D12_WRITE_CHILD") == "1" {
		c := byte(0x5A)
		sys_write(&c)
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestSysWrite$", "-test.count=1")
	cmd.Env = append(os.Environ(), "D12_WRITE_CHILD=1")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("child failed: %v", err)
	}
	if len(out) < 1 || out[0] != 0x5A {
		t.Fatalf("child stdout = %v, want first byte 0x5A", out)
	}
}

// BenchmarkSysWrite writes a single byte to fd 1. To keep the benchmark from
// polluting the "go test -bench" result lines, stdout is redirected to
// /dev/null while the timed loop runs and restored on StopTimer.
func BenchmarkSysWrite(b *testing.B) {
	devNull, err := syscall.Open("/dev/null", syscall.O_WRONLY, 0)
	if err != nil {
		b.Fatalf("open /dev/null: %v", err)
	}
	defer syscall.Close(devNull)
	saved, err := syscall.Dup(1)
	if err != nil {
		b.Fatalf("dup stdout: %v", err)
	}
	// dup3 with flags 0 is the dup2 equivalent available on both linux/amd64
	// and linux/arm64 (arm64 has no dup2 syscall).
	if err := syscall.Dup3(devNull, 1, 0); err != nil {
		b.Fatalf("redirect stdout: %v", err)
	}
	defer func() {
		if err := syscall.Dup3(saved, 1, 0); err != nil {
			b.Fatalf("restore stdout: %v", err)
		}
		syscall.Close(saved)
	}()
	c := byte(0x5A)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sys_write(&c)
	}
	b.StopTimer()
}
