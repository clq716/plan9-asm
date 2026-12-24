package target

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestOpen(t *testing.T) {
	if hackmode != 0 {
		t.Fatalf("hackmode = %d, want 0 (real syscall path)", hackmode)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "f.txt")
	name := append([]byte(path), 0)

	// Create/write through the target open, then read back through the target.
	fd := open(&name[0], syscall.O_WRONLY|syscall.O_CREAT|syscall.O_TRUNC, 0o644)
	if fd < 0 {
		t.Fatalf("open(O_WRONLY|O_CREAT) = %d, want valid fd", fd)
	}
	if _, err := syscall.Write(int(fd), []byte("hello")); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := syscall.Close(int(fd)); err != nil {
		t.Fatalf("close: %v", err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("os.ReadFile: %v", err)
	}
	if string(got) != "hello" {
		t.Fatalf("file content = %q, want %q", got, "hello")
	}

	rfd := open(&name[0], syscall.O_RDONLY, 0)
	if rfd < 0 {
		t.Fatalf("open(O_RDONLY) = %d, want valid fd", rfd)
	}
	buf := make([]byte, len("hello"))
	n, err := syscall.Read(int(rfd), buf)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if n != len("hello") || string(buf[:n]) != "hello" {
		t.Fatalf("read = %q (%d bytes), want %q", buf[:n], n, "hello")
	}
	if err := syscall.Close(int(rfd)); err != nil {
		t.Fatalf("close read fd: %v", err)
	}

	// Missing path must follow the runtime -1 error convention.
	missing := append([]byte(filepath.Join(dir, "missing")), 0)
	if fd2 := open(&missing[0], syscall.O_WRONLY, 0o644); fd2 != -1 {
		t.Fatalf("open(missing) = %d, want -1", fd2)
	}
}

func BenchmarkOpen(b *testing.B) {
	name := []byte("/dev/null\x00")
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fd := open(&name[0], syscall.O_RDONLY, 0)
		if fd < 0 {
			b.Fatalf("open(/dev/null) = %d, want valid fd", fd)
		}
		if err := syscall.Close(int(fd)); err != nil {
			b.Fatalf("close: %v", err)
		}
	}
}
