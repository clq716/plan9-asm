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


// Reference semantics: load the 8-bit value at addr.
func TestRead8(t *testing.T) {
	base := lowPages(1)
	for i := 0; i < 256; i++ {
		want := byte(i * 7)
		*(*byte)(unsafe.Add(unsafe.Pointer(base), i)) = want
		if got := Read8(uint32(base) + uint32(i)); got != want {
			t.Fatalf("byte %d: got %#x want %#x", i, got, want)
		}
	}
}

func BenchmarkRead8(b *testing.B) {
	base := lowPages(1)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sink = Read8(uint32(base))
	}
}

var sink uint8
