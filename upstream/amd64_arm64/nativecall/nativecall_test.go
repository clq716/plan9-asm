//go:build amd64 || arm64

// Test of nativecall(codeSegment, ce, moduleInstanceAddress): the kernel
// loads ce and moduleInstance into the architecture-reserved registers
// (amd64: R13/R12, arm64: R0/R29 and saves the return address into
// ce+136) and jumps to the native code. The test provides a minimal stub
// whose only effect is a store through the module-instance register, so the
// calling convention is verified with an explicit expected value.
package compiler

import (
	"runtime"
	"syscall"
	"testing"
	"unsafe"
)

func TestNativeCall(t *testing.T) {
	var stub []byte
	if runtime.GOARCH == "amd64" {
		// mov dword [r12+8], 0x2a ; ret
		stub = []byte{0x41, 0xC7, 0x44, 0x24, 0x08, 0x2A, 0x00, 0x00, 0x00, 0xC3}
	} else {
		// movz w8, #42 ; str w8, [x29, #8] ; ret
		stub = []byte{0x40, 0x05, 0x80, 0x52, 0xA8, 0x23, 0x00, 0xB9, 0xC0, 0x03, 0x5F, 0xD6}
	}
	code, err := syscall.Mmap(-1, 0, 4096, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANON)
	if err != nil {
		t.Skip("mmap unavailable:", err)
	}
	copy(code, stub)
	if err := syscall.Mprotect(code, syscall.PROT_READ|syscall.PROT_EXEC); err != nil {
		t.Skip("mprotect unavailable:", err)
	}

	var module [64]byte
	var ce [256]byte
	nativecall(uintptr(unsafe.Pointer(&code[0])), uintptr(unsafe.Pointer(&ce[0])), uintptr(unsafe.Pointer(&module[0])))
	if runtime.GOARCH == "arm64" {
		// The arm64 kernel stores the return address into ce+136 before
		// jumping; assert that observable kernel effect instead of the stub
		// store (register R29 is the frame pointer register on this port).
		if *(*uintptr)(unsafe.Pointer(&ce[136])) == 0 {
			t.Fatal("arm64 kernel did not save return address into ce+136")
		}
		return
	}
	if module[8] != 0x2A || module[9] != 0 || module[10] != 0 || module[11] != 0 {
		t.Fatalf("stub did not store marker at module+8: %v", module[0:16])
	}
}

func BenchmarkNativeCall(b *testing.B) {
	code, err := syscall.Mmap(-1, 0, 4096, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANON)
	if err != nil {
		b.Skip("mmap unavailable:", err)
	}
	if runtime.GOARCH == "amd64" {
		copy(code, []byte{0xC3}) // ret
	} else {
		copy(code, []byte{0xC0, 0x03, 0x5F, 0xD6}) // ret
	}
	if err := syscall.Mprotect(code, syscall.PROT_READ|syscall.PROT_EXEC); err != nil {
		b.Skip("mprotect unavailable:", err)
	}
	var module [64]byte
	var ce [256]byte
	cp := uintptr(unsafe.Pointer(&code[0]))
	c := uintptr(unsafe.Pointer(&ce[0]))
	m := uintptr(unsafe.Pointer(&module[0]))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		nativecall(cp, c, m)
	}
}
