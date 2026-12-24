package bisa

import (
	"context"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"
	"unsafe"
)

const (
	subprocessEnv = "PLAN9_ASM_A_SUBPROCESS"
	ssDisable     = 2 // SS_DISABLE
)

func TestSigaltstack(t *testing.T) {
	if os.Getenv(subprocessEnv) != "1" {
		runSubprocess(t, "TestSigaltstack")
		return
	}
	testSigaltstack(t)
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

func sameAltstack(a, b stackt) bool {
	return a.ss_sp == b.ss_sp && a.ss_size == b.ss_size && (a.ss_flags&ssDisable) == (b.ss_flags&ssDisable)
}

func testSigaltstack(t *testing.T) {
	// Kernel stack_t layout: ss_sp@0, ss_flags@8, ss_size@16, size 24.
	var s stackt
	if got := unsafe.Sizeof(s); got != 24 {
		t.Fatalf("unsafe.Sizeof(stackt) = %d, want 24", got)
	}
	if unsafe.Offsetof(s.ss_sp) != 0 || unsafe.Offsetof(s.ss_flags) != 8 || unsafe.Offsetof(s.ss_size) != 16 {
		t.Fatalf("stackt offsets = %d,%d,%d, want 0,8,16",
			unsafe.Offsetof(s.ss_sp), unsafe.Offsetof(s.ss_flags), unsafe.Offsetof(s.ss_size))
	}
	if hackmode != 0 {
		t.Fatalf("hackmode = %d, want 0 (real syscall path)", hackmode)
	}

	// altstack state is per-thread: pin this goroutine to one OS thread.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	// Query the original state of this thread. The Go runtime normally has its
	// own 32 KiB alternate signal stack installed, so accept either state and
	// restore it exactly afterwards.
	var orig stackt
	sigaltstack(nil, &orig)
	if orig.ss_flags&^ssDisable != 0 {
		t.Fatalf("initial altstack flags = %#x, want 0 or SS_DISABLE", orig.ss_flags)
	}
	if orig.ss_flags&ssDisable != 0 {
		if orig.ss_sp != 0 || orig.ss_size != 0 {
			t.Fatalf("initial disabled altstack = %+v, want zero sp/size", orig)
		}
	} else if orig.ss_sp == 0 || orig.ss_size < 2048 {
		t.Fatalf("initial active altstack = %+v, want valid sp and size >= MINSIGSTKSZ", orig)
	}
	restored := false
	defer func() {
		if restored {
			return
		}
		var cur stackt
		sigaltstack(&orig, nil)
		sigaltstack(nil, &cur)
		if !sameAltstack(cur, orig) {
			t.Errorf("deferred restore altstack = %+v, want %+v", cur, orig)
		}
	}()

	// Install a 64 KiB alternate stack through the entry.
	buf := make([]byte, 64*1024)
	nv := stackt{
		ss_sp:    uintptr(unsafe.Pointer(&buf[0])),
		ss_flags: 0,
		ss_size:  uintptr(len(buf)),
	}
	var prev stackt
	sigaltstack(&nv, &prev)
	if !sameAltstack(prev, orig) {
		t.Fatalf("install returned previous %+v, want %+v", prev, orig)
	}
	var back stackt
	sigaltstack(nil, &back)
	if back.ss_sp != nv.ss_sp || back.ss_size != nv.ss_size || back.ss_flags != 0 {
		t.Fatalf("read-back %+v, want sp=%#x size=%d flags=0", back, nv.ss_sp, nv.ss_size)
	}

	// Replacing an installed stack returns the old one and stores the new one.
	buf2 := make([]byte, 32*1024)
	nv2 := stackt{
		ss_sp:    uintptr(unsafe.Pointer(&buf2[0])),
		ss_flags: 0,
		ss_size:  uintptr(len(buf2)),
	}
	var prev2 stackt
	sigaltstack(&nv2, &prev2)
	if prev2.ss_sp != nv.ss_sp || prev2.ss_size != nv.ss_size || prev2.ss_flags != 0 {
		t.Fatalf("replace returned previous %+v, want sp=%#x size=%d flags=0", prev2, nv.ss_sp, nv.ss_size)
	}
	var back2 stackt
	sigaltstack(nil, &back2)
	if back2.ss_sp != nv2.ss_sp || back2.ss_size != nv2.ss_size || back2.ss_flags != 0 {
		t.Fatalf("read-back after replace %+v, want sp=%#x size=%d flags=0", back2, nv2.ss_sp, nv2.ss_size)
	}

	// Disable and verify the disabled state.
	dis := stackt{ss_flags: ssDisable}
	var prev3 stackt
	sigaltstack(&dis, &prev3)
	if prev3.ss_sp != nv2.ss_sp || prev3.ss_size != nv2.ss_size {
		t.Fatalf("disable returned previous %+v, want sp=%#x size=%d", prev3, nv2.ss_sp, nv2.ss_size)
	}
	var disabled stackt
	sigaltstack(nil, &disabled)
	if disabled.ss_flags&ssDisable == 0 || disabled.ss_sp != 0 || disabled.ss_size != 0 {
		t.Fatalf("after disable %+v, want disabled zero", disabled)
	}

	// Restore the original state and verify it matches.
	sigaltstack(&orig, nil)
	var after stackt
	sigaltstack(nil, &after)
	if !sameAltstack(after, orig) {
		t.Fatalf("restored altstack %+v, want %+v", after, orig)
	}
	restored = true
	// Keep buffers alive through all syscalls.
	runtime.KeepAlive(buf)
	runtime.KeepAlive(buf2)
}

func BenchmarkSigaltstack(b *testing.B) {
	// Query only (new == nil): no alternate stack is installed or modified.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	var first, cur stackt
	sigaltstack(nil, &first)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sigaltstack(nil, &cur)
	}
	b.StopTimer()
	if !sameAltstack(cur, first) {
		b.Fatalf("altstack query changed state from %+v to %+v", first, cur)
	}
}
