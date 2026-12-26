package runtime

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestCloseonexec(t *testing.T) {
	dir := t.TempDir()
	f, err := os.Create(filepath.Join(dir, "f.txt"))
	if err != nil {
		t.Fatal(err)
	}
	fd := int(f.Fd())
	defer f.Close()

	closeonexec(int32(fd))

	// Verify via F_GETFD that FD_CLOEXEC (0x1) is now set.
	flags, _, errno := syscall.Syscall(syscall.SYS_FCNTL, uintptr(fd), 1 /* F_GETFD */, 0)
	if errno != 0 {
		t.Fatalf("fcntl F_GETFD: %v", errno)
	}
	if flags&0x1 == 0 {
		t.Fatalf("FD_CLOEXEC not set after closeonexec: flags=%#x", flags)
	}
}

func BenchmarkCloseonexec(b *testing.B) {
	dir := b.TempDir()
	f, err := os.Create(filepath.Join(dir, "f.txt"))
	if err != nil {
		b.Fatal(err)
	}
	defer f.Close()
	fd := int32(f.Fd())
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		closeonexec(fd)
	}
}
