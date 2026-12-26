package target

import (
	"syscall"
	"testing"
	"unsafe"
)

const (
	madvNormal   = 0 // MADV_NORMAL
	madvDontneed = 4 // MADV_DONTNEED
)

func TestMadvise(t *testing.T) {
	if hackmode != 0 {
		t.Fatalf("hackmode = %d, want 0 (real syscall path)", hackmode)
	}
	const page = 4096
	p, err := syscall.Mmap(-1, 0, 2*page, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANONYMOUS)
	if err != nil {
		t.Fatalf("stdlib mmap: %v", err)
	}
	defer syscall.Munmap(p)
	for i := range p {
		p[i] = 0xAA
	}
	addr := unsafe.Pointer(&p[0])

	if got := madvise(addr, page, madvNormal); got != 0 {
		t.Fatalf("MADV_NORMAL = %d, want 0", got)
	}
	if got := madvise(unsafe.Pointer(uintptr(1)), page, madvNormal); got != -int32(syscall.EINVAL) {
		t.Fatalf("madvise(unaligned) = %d, want %d", got, -int32(syscall.EINVAL))
	}
	if got := madvise(addr, page, madvDontneed); got != 0 {
		t.Fatalf("MADV_DONTNEED = %d, want 0", got)
	}
	for i := 0; i < page; i++ {
		if p[i] != 0 {
			t.Fatalf("byte %d after MADV_DONTNEED = %#x, want 0", i, p[i])
		}
	}
	for i := page; i < len(p); i++ {
		if p[i] != 0xAA {
			t.Fatalf("second page byte %d changed to %#x, want 0xAA (range leak)", i, p[i])
		}
	}
}

func BenchmarkMadvise(b *testing.B) {
	const page = 4096
	p, err := syscall.Mmap(-1, 0, page, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANONYMOUS)
	if err != nil {
		b.Fatalf("stdlib mmap: %v", err)
	}
	defer syscall.Munmap(p)
	addr := unsafe.Pointer(&p[0])
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if got := madvise(addr, page, madvNormal); got != 0 {
			b.Fatalf("MADV_NORMAL = %d, want 0", got)
		}
	}
}
