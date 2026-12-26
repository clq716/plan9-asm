package reg

import (
	"syscall"
	"testing"
	"unsafe"
)

// lowPages mmaps writable pages at fixed low addresses (<2^32): the reg
// assembly truncates the address argument to 32 bits, so ordinary heap
// addresses (0xc000...) cannot be used and an ignored hint would silently
// return an address above 2^32. MAP_FIXED keeps the address exact.
func lowPages(n int) uintptr {
	var last error
	for _, hint := range []uintptr{0x10000000, 0x20000000, 0x30000000, 0x7f000000} {
		prot := uintptr(syscall.PROT_READ | syscall.PROT_WRITE)
		flags := uintptr(syscall.MAP_PRIVATE|syscall.MAP_ANONYMOUS|syscall.MAP_FIXED)
		ret, _, errno := syscall.RawSyscall6(syscall.SYS_MMAP, hint, uintptr(4096*n), prot, flags, ^uintptr(0), 0)
		if errno == 0 && ret == hint {
			return ret
		}
		last = errno
	}
	panic("mmap at fixed low hint failed: " + last.Error())
}


// Reference semantics: store the 32-bit value at addr.
func TestWrite(t *testing.T) {
	base := lowPages(1)
	for _, v := range []uint32{0, 1, 0x80000000, 0xFFFFFFFF, 0x12345678} {
		Write(uint32(base), v)
		if got := *(*uint32)(unsafe.Pointer(base)); got != v {
			t.Fatalf("Write(base, %#x): read back %#x", v, got)
		}
	}
	for off := uint32(4); off < 64; off += 4 {
		Write(uint32(base)+off, 0xABCD0000+off)
		if got := *(*uint32)(unsafe.Add(unsafe.Pointer(base), off)); got != 0xABCD0000+off {
			t.Fatalf("offset %d: got %#x", off, got)
		}
	}
}

func BenchmarkWrite(b *testing.B) {
	base := lowPages(1)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Write(uint32(base), uint32(i))
	}
}
