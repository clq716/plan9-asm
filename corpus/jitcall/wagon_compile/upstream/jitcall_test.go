package compile

import (
	"syscall"
	"testing"
	"unsafe"
)

// jitcall jumps to native machine code pointed to by *asm. The test mmaps an
// RW page, writes two tiny code blobs (mov eax/imm; ret), makes them RX and
// asserts the returned RAX equals the immediate.
func execPage(t *testing.T, code []byte) unsafe.Pointer {
	t.Helper()
	ret, _, errno := syscall.RawSyscall6(syscall.SYS_MMAP, 0, 4096,
		syscall.PROT_READ|syscall.PROT_WRITE,
		uintptr(syscall.MAP_PRIVATE|syscall.MAP_ANONYMOUS), ^uintptr(0), 0)
	if errno != 0 {
		t.Fatalf("mmap: %v", errno)
	}
	page := unsafe.Pointer(ret)
	// jitcall dereferences *asm to get the code address: store the code
	// pointer in the first word, the code itself right after it.
	codeAddr := ret + 256
	for i := 0; i < 8; i++ {
		(*[4096]byte)(page)[i] = byte(codeAddr >> (8 * i))
	}
	buf := (*[4096]byte)(unsafe.Pointer(codeAddr))[:len(code)]
	copy(buf, code)
	if errno := syscall.Mprotect((*[4096]byte)(page)[:4096], syscall.PROT_READ|syscall.PROT_EXEC); errno != nil {
		t.Fatalf("mprotect: %v", errno)
	}
	return page
}

func runJit(t *testing.T, code []byte) uint64 {
	t.Helper()
	page := execPage(t, code)
	var stack, locals, globals []uint64
	var mem []byte
	return jitcall(page, &stack, &locals, &globals, &mem)
}

func TestJitcall(t *testing.T) {
	// jitcall is NOFRAME and does not store the ABI0 result slot, so the
	// injected code writes its result to 48(SP) = the uint64 return slot
	// (args occupy 0..39, ret at 40..47 of the caller-made frame, plus the
	// 8-byte return address at 0(SP) when the injected code runs).
	movRaxRetSlot := func(imm uint64) []byte {
		c := []byte{0x48, 0xC7, 0xC0, 0, 0, 0, 0, // mov rax, imm32 (sign-ext)
			0x48, 0x89, 0x44, 0x24, 0x30, // mov [rsp+48], rax
			0xC3}
		for i := 0; i < 4; i++ {
			c[3+i] = byte(imm >> (8 * i))
		}
		return c
	}
	if got := runJit(t, movRaxRetSlot(42)); got != 42 {
		t.Fatalf("jitcall(42) = %d, want 42", got)
	}
	if got := runJit(t, movRaxRetSlot(0x12345678)); got != 0x12345678 {
		t.Fatalf("jitcall(0x12345678) = %#x, want 0x12345678", got)
	}
	if got := runJit(t, movRaxRetSlot(0)); got != 0 {
		t.Fatalf("jitcall(0) = %d, want 0", got)
	}
}

func BenchmarkJitcall(b *testing.B) {
	ret, _, errno := syscall.RawSyscall6(syscall.SYS_MMAP, 0, 4096,
		syscall.PROT_READ|syscall.PROT_WRITE,
		uintptr(syscall.MAP_PRIVATE|syscall.MAP_ANONYMOUS), ^uintptr(0), 0)
	if errno != 0 {
		b.Fatal(errno)
	}
	page := (*[4096]byte)(unsafe.Pointer(ret))[:512]
	codeAddr := ret + 256
	for i := 0; i < 8; i++ {
		page[i] = byte(codeAddr >> (8 * i))
	}
	copy(page[256:], []byte{0x48, 0xC7, 0xC0, 0x2A, 0, 0, 0, // mov rax, 42
		0x48, 0x89, 0x44, 0x24, 0x30, // mov [rsp+48], rax
		0xC3})
	if errno := syscall.Mprotect((*[4096]byte)(unsafe.Pointer(ret))[:4096], syscall.PROT_READ|syscall.PROT_EXEC); errno != nil {
		b.Fatal(errno)
	}
	var stack, locals, globals []uint64
	var mem []byte
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		jitcall(unsafe.Pointer(ret), &stack, &locals, &globals, &mem)
	}
}
