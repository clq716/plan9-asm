//go:build amd64 || arm64

// Test of setNonblock(fd): fcntl F_GETFL then F_SETFL|O_NONBLOCK.
// Expectation: after the call, F_GETFL reports the O_NONBLOCK bit set.
package nbset

import (
	"syscall"
	"testing"
)

func TestSetNonblock(t *testing.T) {
	var fds [2]int
	if err := syscall.Pipe(fds[:]); err != nil {
		t.Skip("pipe unavailable:", err)
	}
	defer syscall.Close(fds[0])
	defer syscall.Close(fds[1])
	setNonblock(int32(fds[0]))
	fl, _, errc := syscall.Syscall(syscall.SYS_FCNTL, uintptr(fds[0]), 3, 0)
	if errc != 0 {
		t.Fatal(errc)
	}
	if fl&0x800 == 0 {
		t.Fatalf("flags = %#x, want O_NONBLOCK (0x800) set", fl)
	}
}

func BenchmarkSetNonblock(b *testing.B) {
	var fds [2]int
	if err := syscall.Pipe(fds[:]); err != nil {
		b.Skip(err)
	}
	defer syscall.Close(fds[0])
	defer syscall.Close(fds[1])
	fd := int32(fds[0])
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		setNonblock(fd)
	}
}
