package target

import (
	"syscall"
	"testing"
	"unsafe"
)

const (
	timerSigevSignal    = 0 // SIGEV_SIGNAL
	timerClockMonotonic = 1 // CLOCK_MONOTONIC
)

func rawTimerCreate(tid *int32) syscall.Errno {
	var sev [8]uint64 // 64-byte kernel struct sigevent, zeroed
	*(*int32)(unsafe.Add(unsafe.Pointer(&sev[0]), 8)) = int32(syscall.SIGWINCH) // sigev_signo
	*(*int32)(unsafe.Add(unsafe.Pointer(&sev[0]), 12)) = timerSigevSignal       // sigev_notify
	_, _, errno := syscall.Syscall(syscall.SYS_TIMER_CREATE, uintptr(timerClockMonotonic), uintptr(unsafe.Pointer(&sev[0])), uintptr(unsafe.Pointer(tid)))
	return errno
}

func rawTimerGettime(tid int32, cur *itimerspec) syscall.Errno {
	_, _, errno := syscall.Syscall(syscall.SYS_TIMER_GETTIME, uintptr(tid), uintptr(unsafe.Pointer(cur)), 0)
	return errno
}

func rawTimerDelete(tid int32) syscall.Errno {
	_, _, errno := syscall.Syscall(syscall.SYS_TIMER_DELETE, uintptr(tid), 0, 0)
	return errno
}

func TestTimerSettime(t *testing.T) {
	if hackmode != 0 {
		t.Fatalf("hackmode = %d, want 0 (real syscall path)", hackmode)
	}
	if unsafe.Sizeof(timespec{}) != 16 {
		t.Fatalf("sizeof(timespec) = %d, want 16", unsafe.Sizeof(timespec{}))
	}
	if unsafe.Sizeof(itimerspec{}) != 32 {
		t.Fatalf("sizeof(itimerspec) = %d, want 32", unsafe.Sizeof(itimerspec{}))
	}
	var zero itimerspec

	// Invalid timerid returns -EINVAL.
	if got := timer_settime(-1, 0, &zero, nil); got != -int32(syscall.EINVAL) {
		t.Fatalf("timer_settime(-1) = %d, want %d", got, -int32(syscall.EINVAL))
	}

	// Real POSIX timer with SIGEV_SIGNAL (SIGWINCH): create via raw syscall, arm, read, disarm.
	var tid int32
	if errno := rawTimerCreate(&tid); errno != 0 {
		t.Fatalf("timer_create: %v", errno)
	}
	defer rawTimerDelete(tid)
	var cur itimerspec
	if errno := rawTimerGettime(tid, &cur); errno != 0 {
		t.Fatalf("timer_gettime fresh: %v", errno)
	}
	if cur.Value != (timespec{}) || cur.Interval != (timespec{}) {
		t.Fatalf("fresh timer = %+v, want zero", cur)
	}

	want := itimerspec{Value: timespec{Sec: 100}}
	var old itimerspec
	if got := timer_settime(tid, 0, &want, &old); got != 0 {
		t.Fatalf("timer_settime(arm) = %d, want 0", got)
	}
	if old.Value != (timespec{}) || old.Interval != (timespec{}) {
		t.Fatalf("arm old = %+v, want zero", old)
	}
	if errno := rawTimerGettime(tid, &cur); errno != 0 {
		t.Fatalf("timer_gettime armed: %v", errno)
	}
	if cur.Value.Sec <= 0 || cur.Value.Sec > 100 || cur.Interval != (timespec{}) {
		t.Fatalf("armed timer = %+v, want remaining in (0,100] and zero interval", cur)
	}

	var old2 itimerspec
	if got := timer_settime(tid, 0, &zero, &old2); got != 0 {
		t.Fatalf("timer_settime(disarm) = %d, want 0", got)
	}
	if old2.Value.Sec < 90 || old2.Value.Sec > 100 {
		t.Fatalf("disarm old = %+v, want ~100s remaining", old2)
	}
	if errno := rawTimerGettime(tid, &cur); errno != 0 {
		t.Fatalf("timer_gettime disarmed: %v", errno)
	}
	if cur.Value != (timespec{}) || cur.Interval != (timespec{}) {
		t.Fatalf("disarmed timer = %+v, want zero", cur)
	}

	// Repeated disarm with old=nil is idempotent.
	if got := timer_settime(tid, 0, &zero, nil); got != 0 {
		t.Fatalf("timer_settime(idempotent disarm) = %d, want 0", got)
	}
}

func BenchmarkTimerSettime(b *testing.B) {
	var tid int32
	if errno := rawTimerCreate(&tid); errno != 0 {
		b.Fatalf("timer_create: %v", errno)
	}
	defer rawTimerDelete(tid)
	var zero itimerspec
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if got := timer_settime(tid, 0, &zero, nil); got != 0 {
			b.Fatalf("timer_settime = %d, want 0", got)
		}
	}
	b.StopTimer()
	var cur itimerspec
	if errno := rawTimerGettime(tid, &cur); errno != 0 {
		b.Fatalf("timer_gettime: %v", errno)
	}
	if cur.Value != (timespec{}) || cur.Interval != (timespec{}) {
		b.Fatalf("benchmark changed timer state: %+v", cur)
	}
}
