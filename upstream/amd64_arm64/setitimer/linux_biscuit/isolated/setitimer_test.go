//go:build amd64 || arm64

// Test of setitimer (biscuit runtime fork). The kernel consults
// runtime·hackmode and jumps to ·hack_setitimer when set; the slice
// carries neither symbol, so the wrapper rebinds them and the test provides
// stand-ins (hackmode = 0 keeps the syscall path). Expectations mirror the
// ITIMER_REAL arm/read-back test.
package bitimer

import (
	"testing"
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

var hackmode uintptr

func hack_setitimer(mode int32, new, old *itimerval) {}

func TestSetitimer(t *testing.T) {
	var nv itimerval
	nv.value.sec = 2
	var old itimerval
	setitimer(0, &nv, &old)
	var zero itimerval
	var cur itimerval
	setitimer(0, &zero, &cur)
	if cur.value.sec < 0 || cur.value.sec > 2 {
		t.Fatalf("remaining sec = %d, want in [0,2]", cur.value.sec)
	}
	if cur.value.sec == 0 && cur.value.nsec == 0 {
		t.Fatal("timer did not arm")
	}
}

func BenchmarkSetitimer(b *testing.B) {
	var nv, old itimerval
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		setitimer(3, &nv, &old)
	}
}
