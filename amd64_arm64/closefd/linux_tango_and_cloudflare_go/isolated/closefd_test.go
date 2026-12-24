//go:build amd64 || arm64

// Test of closefd(fd): SYS_close wrapper. Expectations: closing an open fd
// returns 0; closing an invalid fd returns -1 (the kernel clamps negative
// errnos to -1).
package sysclose

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestClosefd(t *testing.T) {
	f := filepath.Join(t.TempDir(), "f.txt")
	fp, err := os.OpenFile(f, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	fd := int32(fp.Fd())
	if rc := closefd(fd); rc != 0 {
		t.Fatalf("closefd(open fd) = %d, want 0", rc)
	}
	if rc := closefd(-1); rc != -1 {
		t.Fatalf("closefd(-1) = %d, want -1", rc)
	}
	if rc := closefd(999999); rc != -1 {
		t.Fatalf("closefd(bad) = %d, want -1", rc)
	}
}

func BenchmarkClosefd(b *testing.B) {
	var fds [2]int
	if err := syscall.Pipe(fds[:]); err != nil {
		b.Skip("pipe unavailable:", err)
	}
	defer syscall.Close(fds[0])
	fd := int32(fds[1])
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		closefd(fd)
		newfd, _ := syscall.Dup(int(fd))
		fd = int32(newfd)
	}
}
