package setittimer

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

const (
	subprocessEnv = "PLAN9_ASM_A_SUBPROCESS"
	itimerReal    = 0
)

func TestSetitimer(t *testing.T) {
	if os.Getenv(subprocessEnv) != "1" {
		runSubprocess(t, "TestSetitimer")
		return
	}
	testSetitimer(t)
}

func runSubprocess(t *testing.T, name string) {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "-test.run=^"+name+"$", "-test.v", "-test.count=1")
	cmd.Env = append(os.Environ(), subprocessEnv+"=1")
	out, err := cmd.CombinedOutput()
	t.Logf("isolated child %s output:\n%s", name, out)
	if ctx.Err() == context.DeadlineExceeded {
		t.Fatalf("%s: isolated child timed out", name)
	}
	if err != nil {
		t.Fatalf("%s: isolated child failed: %v", name, err)
	}
	if !strings.Contains(string(out), "--- PASS: "+name) {
		t.Fatalf("%s: isolated child did not report PASS", name)
	}
}

// oracleSetitimer issues the raw setitimer syscall (independent of the target
// assembly). Note: on Linux a NULL new_value disarms the timer while returning
// the previous value, so reading without modifying state uses getitimer.
func oracleSetitimer(which int32, nv, old *itimerval) int32 {
	var np, op uintptr
	if nv != nil {
		np = uintptr(unsafe.Pointer(nv))
	}
	if old != nil {
		op = uintptr(unsafe.Pointer(old))
	}
	r, _, errno := syscall.Syscall(syscall.SYS_SETITIMER, uintptr(which), np, op)
	if errno != 0 {
		return -int32(errno)
	}
	return int32(r)
}

func getitimerRaw(which int32, cur *itimerval) int32 {
	r, _, errno := syscall.Syscall(syscall.SYS_GETITIMER, uintptr(which), uintptr(unsafe.Pointer(cur)), 0)
	if errno != 0 {
		return -int32(errno)
	}
	return int32(r)
}

func remainingUS(v timeval) int64 {
	return v.sec*1_000_000 + v.usec
}

func testSetitimer(t *testing.T) {
	// Kernel struct itimerval { timeval interval; timeval value; } = 32 bytes.
	var iv itimerval
	var tv timeval
	if got := unsafe.Sizeof(iv); got != 32 {
		t.Fatalf("unsafe.Sizeof(itimerval) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(tv); got != 16 {
		t.Fatalf("unsafe.Sizeof(timeval) = %d, want 16", got)
	}
	if unsafe.Offsetof(iv.interval) != 0 || unsafe.Offsetof(iv.value) != 16 ||
		unsafe.Offsetof(tv.sec) != 0 || unsafe.Offsetof(tv.usec) != 8 {
		t.Fatalf("itimerval/timeval layout mismatch")
	}

	// Save the real timer through an independent raw syscall and restore it.
	var orig itimerval
	if got := getitimerRaw(itimerReal, &orig); got != 0 {
		t.Fatalf("oracle getitimer ITIMER_REAL = %d, want 0", got)
	}
	defer func() {
		if got := oracleSetitimer(itimerReal, &orig, nil); got != 0 {
			t.Errorf("deferred restore ITIMER_REAL = %d, want 0", got)
		}
	}()
	if orig.interval != (timeval{}) || orig.value != (timeval{}) {
		t.Fatalf("ITIMER_REAL initially %+v, want disarmed", orig)
	}

	// 1) Arm a 2s one-shot through the assembly entry; read back via getitimer.
	var armed itimerval
	armed.value = timeval{sec: 2}
	var prev itimerval
	setitimer(itimerReal, &armed, &prev)
	if prev != orig {
		t.Fatalf("arm returned previous %+v, want %+v", prev, orig)
	}
	var cur itimerval
	if got := getitimerRaw(itimerReal, &cur); got != 0 {
		t.Fatalf("getitimer after arm = %d, want 0", got)
	}
	if cur.interval != (timeval{}) {
		t.Fatalf("one-shot interval = %+v, want 0", cur.interval)
	}
	if rem := remainingUS(cur.value); rem <= 0 || rem > 2_000_000 {
		t.Fatalf("remaining = %d us, want (0, 2s]", rem)
	}

	// 2) setitimer with new == nil returns the previous value and disarms.
	var nilNew itimerval
	setitimer(itimerReal, nil, &nilNew)
	if nilNew.interval != (timeval{}) {
		t.Fatalf("nil-new returned interval %+v, want 0", nilNew.interval)
	}
	if rem := remainingUS(nilNew.value); rem <= 0 || rem > 2_000_000 {
		t.Fatalf("nil-new returned remaining = %d us, want (0, 2s]", rem)
	}
	if got := getitimerRaw(itimerReal, &cur); got != 0 || cur != (itimerval{}) {
		t.Fatalf("after nil-new getitimer = (%d, %+v), want 0 and zero", got, cur)
	}

	// 3) Disarm through the assembly entry; previous value is returned.
	if got := oracleSetitimer(itimerReal, &armed, nil); got != 0 {
		t.Fatalf("oracle arm = %d, want 0", got)
	}
	var zero itimerval
	var disarmedOld itimerval
	setitimer(itimerReal, &zero, &disarmedOld)
	if disarmedOld.interval != (timeval{}) {
		t.Fatalf("disarm returned interval %+v, want 0", disarmedOld.interval)
	}
	if rem := remainingUS(disarmedOld.value); rem <= 0 || rem > 2_000_000 {
		t.Fatalf("disarm returned remaining = %d us, want (0, 2s]", rem)
	}
	if got := getitimerRaw(itimerReal, &cur); got != 0 || cur != (itimerval{}) {
		t.Fatalf("after disarm getitimer = (%d, %+v), want 0 and zero", got, cur)
	}

	// 4) Arm through the oracle, then disarm via the entry reading back the
	//    oracle-armed remaining time.
	if got := oracleSetitimer(itimerReal, &armed, nil); got != 0 {
		t.Fatalf("oracle arm 2 = %d, want 0", got)
	}
	var q itimerval
	setitimer(itimerReal, nil, &q)
	if q.interval != (timeval{}) {
		t.Fatalf("asm nil-new after oracle arm interval = %+v, want 0", q.interval)
	}
	if rem := remainingUS(q.value); rem <= 0 || rem > 2_000_000 {
		t.Fatalf("asm nil-new after oracle arm remaining = %d us, want (0, 2s]", rem)
	}
	if got := getitimerRaw(itimerReal, &cur); got != 0 || cur != (itimerval{}) {
		t.Fatalf("after asm nil-new getitimer = (%d, %+v), want 0 and zero", got, cur)
	}

	// 5) Periodic interval field round-trip through the assembly entry
	//    (5s initial, 1s interval), then disarm before it can fire.
	var per itimerval
	per.interval = timeval{sec: 1}
	per.value = timeval{sec: 5}
	var perPrev itimerval
	setitimer(itimerReal, &per, &perPrev)
	if perPrev != (itimerval{}) {
		t.Fatalf("periodic arm returned previous %+v, want zero", perPrev)
	}
	if got := getitimerRaw(itimerReal, &cur); got != 0 {
		t.Fatalf("getitimer periodic = %d, want 0", got)
	}
	if cur.interval != (timeval{sec: 1}) {
		t.Fatalf("periodic interval = %+v, want 1s", cur.interval)
	}
	if rem := remainingUS(cur.value); rem <= 0 || rem > 5_000_000 {
		t.Fatalf("periodic remaining = %d us, want (0, 5s]", rem)
	}
	var perOld itimerval
	setitimer(itimerReal, &zero, &perOld)
	if perOld.interval != (timeval{sec: 1}) {
		t.Fatalf("periodic disarm returned interval %+v, want 1s", perOld.interval)
	}
	if rem := remainingUS(perOld.value); rem <= 0 || rem > 5_000_000 {
		t.Fatalf("periodic disarm returned remaining = %d us, want (0, 5s]", rem)
	}
	if got := getitimerRaw(itimerReal, &cur); got != 0 || cur != (itimerval{}) {
		t.Fatalf("after periodic disarm getitimer = (%d, %+v), want 0 and zero", got, cur)
	}

	// 6) Restore the original timer state through the entry and verify.
	setitimer(itimerReal, &orig, nil)
	if got := getitimerRaw(itimerReal, &cur); got != 0 || cur != orig {
		t.Fatalf("restored state = (%d, %+v), want %+v", got, cur, orig)
	}
}

func BenchmarkSetitimer(b *testing.B) {
	// setitimer has no pure query form: a NULL new_value disarms and returns.
	// The benchmark repeatedly disarms an already-disarmed zero timer, so the
	// observable timer state never changes.
	var zero, old itimerval
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		setitimer(itimerReal, &zero, &old)
	}
	b.StopTimer()
	var cur itimerval
	if got := getitimerRaw(itimerReal, &cur); got != 0 || cur != (itimerval{}) {
		b.Fatalf("ITIMER_REAL after disarm benchmark = (%d, %+v), want 0 and zero", got, cur)
	}
}
