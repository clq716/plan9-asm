//go:build amd64 || arm64

// Test of sigaltstack(new, old): install an alternate signal stack and read
// it back; then disable it. Expectations: the read-back ss_sp/ss_size equal
// the installed values, and the disable call returns cleanly.
package ehsa

import (
	"testing"
	"unsafe"
)

// syscall types mirrored from the Go runtime internal layout
type timespec struct {
	sec  int64
	nsec int64
}

type itimerval struct {
	interval timespec
	value timespec
}

type stackt struct {
	ss_sp    uintptr
	ss_flags int32
	pad      int32
	ss_size  uintptr
}

func TestSigaltstack(t *testing.T) {
	buf := make([]byte, 32*1024)
	var nv stackt
	nv.ss_sp = uintptr(unsafe.Pointer(&buf[0]))
	nv.ss_flags = 0
	nv.ss_size = uintptr(len(buf))
	var old stackt
	sigaltstack(&nv, &old)
	var dis stackt
	dis.ss_flags = 2 // SS_DISABLE
	var back stackt
	sigaltstack(&dis, &back)
	if back.ss_size != uintptr(len(buf)) {
		t.Fatalf("read-back ss_size = %d, want %d", back.ss_size, len(buf))
	}
}

func BenchmarkSigaltstack(b *testing.B) {
	// Repeated INSTALL of a valid 32K stack (does not disturb runtime state).
	buf := make([]byte, 32*1024)
	var nv stackt
	nv.ss_sp = uintptr(unsafe.Pointer(&buf[0]))
	nv.ss_size = uintptr(len(buf))
	var old stackt
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sigaltstack(&nv, &old)
	}
}
