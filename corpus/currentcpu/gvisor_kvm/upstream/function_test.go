//go:build amd64

package kvm

import (
	"runtime"
	"syscall"
	"testing"
	"unsafe"
)

// vCPU stands in for the virtual CPU the entry struct points at.
type vCPU struct{ id int }

const (
	archSetGS      = 0x1001
	archGetGS      = 0x1004
	entryCPUSelf   = 272 // ENTRY_CPU_SELF: the offset the assembly reads from GS
	entrySizeBytes = 512
)

// setGSBase points the GS base of the current thread at addr and returns a
// function that restores the previous base. Go on linux/amd64 keeps its TLS
// in FS, so GS is free to use here.
func setGSBase(tb testing.TB, addr uintptr) (restore func()) {
	tb.Helper()
	var old uintptr
	if _, _, errno := syscall.Syscall(syscall.SYS_ARCH_PRCTL, archGetGS, uintptr(unsafe.Pointer(&old)), 0); errno != 0 {
		tb.Fatalf("ARCH_GET_GS: %v", errno)
	}
	if _, _, errno := syscall.Syscall(syscall.SYS_ARCH_PRCTL, archSetGS, addr, 0); errno != 0 {
		tb.Fatalf("ARCH_SET_GS(%#x): %v", addr, errno)
	}
	return func() {
		syscall.Syscall(syscall.SYS_ARCH_PRCTL, archSetGS, old, 0)
	}
}

// newEntry returns a stand-in for gVisor's per-CPU entry struct whose
// cpuSelf field at ENTRY_CPU_SELF holds cpu.
func newEntry(cpu *vCPU) []byte {
	entry := make([]byte, entrySizeBytes)
	*(*unsafe.Pointer)(unsafe.Pointer(&entry[entryCPUSelf])) = unsafe.Pointer(cpu)
	return entry
}

func TestCurrentCPU(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	for _, id := range []int{1, 2} {
		cpu := &vCPU{id: id}
		entry := newEntry(cpu)
		restore := setGSBase(t, uintptr(unsafe.Pointer(&entry[0])))

		got := currentCPU()
		restore()
		if got != cpu {
			t.Errorf("cpu %d: currentCPU() = %p, want %p", id, got, cpu)
		}
	}
}

func BenchmarkCurrentCPU(b *testing.B) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	entry := newEntry(&vCPU{id: 1})
	restore := setGSBase(b, uintptr(unsafe.Pointer(&entry[0])))
	defer restore()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		currentCPUSink = currentCPU()
	}
}

var currentCPUSink *vCPU
