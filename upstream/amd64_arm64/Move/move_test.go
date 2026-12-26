//go:build amd64 || arm64

// Test of Move(dst uint32, src uint32): both arguments are 32-bit addresses
// (TamaGo targets 32-bit address spaces); the kernel copies *src to *dst and
// zeroes *src. The test mmaps a page at a fixed address below 4 GiB
// (raw mmap syscall, since syscall.Mmap has no address parameter) so the
// truncated pointers stay valid on 64-bit verification hosts.
package reg

import (
	"syscall"
	"testing"
	"unsafe"
)

func lowPage(t testing.TB) []byte {
	const SYS_MMAP = 9 // linux
	prot := uintptr(syscall.PROT_READ | syscall.PROT_WRITE)
	flags := uintptr(syscall.MAP_PRIVATE | syscall.MAP_ANONYMOUS | 0x10 /* MAP_FIXED */)
	ptr, _, errno := syscall.RawSyscall6(syscall.SYS_MMAP, 0x10000000, 4096, prot, flags, 0, 0)
	if errno != 0 || ptr != 0x10000000 {
		t.Skip("low mmap unavailable")
	}
	return unsafe.Slice((*byte)(unsafe.Pointer(ptr)), 4096)
}

func TestMove(t *testing.T) {
	page := lowPage(t)
	src := (*uint32)(unsafe.Pointer(&page[0]))
	dst := (*uint32)(unsafe.Pointer(&page[4]))
	*src = 22
	*dst = 11
	Move(uint32(uintptr(unsafe.Pointer(dst))), uint32(uintptr(unsafe.Pointer(src))))
	if *dst != 22 {
		t.Fatalf("dst = %d, want 22 (copied from src)", *dst)
	}
	if *src != 0 {
		t.Fatalf("src = %d, want 0 (zeroed by Move)", *src)
	}
}

func BenchmarkMove(b *testing.B) {
	page := lowPage(b)
	src := (*uint32)(unsafe.Pointer(&page[0]))
	dst := (*uint32)(unsafe.Pointer(&page[4]))
	s := uint32(uintptr(unsafe.Pointer(src)))
	d := uint32(uintptr(unsafe.Pointer(dst)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		*src = uint32(i)
		Move(d, s)
	}
}
