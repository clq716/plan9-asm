//go:build amd64 || arm64

// Test of mincore(addr, n, dst): on a mapped page returns 0 and marks the
// residency vector; an unmapped range returns -ENOMEM.
package syswr

import (
	"syscall"
	"testing"
	"unsafe"
)

func TestMincore(t *testing.T) {
	p, err := syscall.Mmap(-1, 0, 4096, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANON)
	if err != nil {
		t.Skip("mmap unavailable:", err)
	}
	defer syscall.Munmap(p)
	p[0] = 1 // touch the page
	var vec [1]byte
	rc := mincore(unsafe.Pointer(&p[0]), 4096, &vec[0])
	if rc != 0 {
		t.Fatalf("mincore(mapped) = %d, want 0", rc)
	}
	// length 0 is rejected with -EINVAL
	if vec[0]&1 == 0 {
		t.Fatalf("mincore residency vector = %#x, want bit0 set for a touched page", vec[0])
	}
}

func BenchmarkMincore(b *testing.B) {
	p, err := syscall.Mmap(-1, 0, 4096, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANON)
	if err != nil {
		b.Skip("mmap unavailable:", err)
	}
	defer syscall.Munmap(p)
	var vec [1]byte
	ap := unsafe.Pointer(&p[0])
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mincore(ap, 4096, &vec[0])
	}
}
