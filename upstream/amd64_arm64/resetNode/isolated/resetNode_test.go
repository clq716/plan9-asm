package lscq

// uint128 layout: two uint64 words (the asm writes the result pair to the
// two return slots). Alignment requirements come from CMPXCHG16B on amd64 /
// exclusive pair access on arm64, so tests use mmap'd page-aligned memory.

import (
	"syscall"
	"testing"
	"unsafe"
)

type uint128 struct {
	val0 uint64
	val1 uint64
}

func mmapPage(t *testing.T) []byte {
	t.Helper()
	buf, err := syscall.Mmap(-1, 0, 4096, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANONYMOUS)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { syscall.Munmap(buf) })
	return buf
}


// resetNode clears the word at addr+8 and sets bit 62 of the word at addr.
func TestResetNode(t *testing.T) {
	page := mmapPage(t)
	w := (*[512]uint64)(unsafe.Pointer(&page[0]))
	w[0] = 0x4000000000000000
	w[1] = 0xDEADBEEFCAFEBABE
	resetNode(unsafe.Pointer(&w[0]))
	if w[1] != 0 {
		t.Fatalf("word at addr+8 = %#x, want 0", w[1])
	}
	if w[0] != 0x4000000000000000 {
		t.Fatalf("word at addr = %#x, want bit62 set only", w[0])
	}
	w[0] = 0x0000000000000005
	resetNode(unsafe.Pointer(&w[0]))
	if w[0] != 0x4000000000000005 {
		t.Fatalf("word at addr = %#x, want 0x4000000000000005", w[0])
	}
}

func BenchmarkResetNode(b *testing.B) {
	page, err := syscall.Mmap(-1, 0, 4096, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANONYMOUS)
	if err != nil {
		b.Fatal(err)
	}
	w := (*[512]uint64)(unsafe.Pointer(&page[0]))
	addr := unsafe.Pointer(&w[0])
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		resetNode(addr)
	}
}