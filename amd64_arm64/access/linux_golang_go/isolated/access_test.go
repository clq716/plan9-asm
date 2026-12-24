//go:build amd64 || arm64

// Test of access(name, mode): faccessat(AT_FDCWD). Explicit expectations:
// existing file F_OK = 0; nonexistent = -ENOENT.
package syswr

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func cstr(s string) []byte {
	b := append([]byte(s), 0)
	return b
}

func TestAccess(t *testing.T) {
	f := filepath.Join(t.TempDir(), "exists.txt")
	if err := os.WriteFile(f, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if rc := access(&cstr(f)[0], 0); rc != 0 {
		t.Fatalf("access(existing, F_OK) = %d, want 0", rc)
	}
	miss := filepath.Join(t.TempDir(), "missing.txt")
	if rc := access(&cstr(miss)[0], 0); rc != -int32(syscall.ENOENT) {
		t.Fatalf("access(missing, F_OK) = %d, want %d", rc, -int32(syscall.ENOENT))
	}
}

func BenchmarkAccess(b *testing.B) {
	f := cstr("/etc/hosts")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		access(&f[0], 0)
	}
}
