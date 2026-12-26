package target

import (
	"context"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

const subprocessEnv = "PLAN9_ASM_SUBPROCESS"

func TestRtsigprocmask(t *testing.T) {
	switch os.Getenv(subprocessEnv) {
	case "1":
		testRtsigprocmask(t)
		return
	case "crash":
		crashRtsigprocmask(t)
		return
	}
	runSubprocess(t, "TestRtsigprocmask", subprocessEnv+"=1")

	// Independent child: size=0 must hit the body's design crash path.
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "-test.run=^TestRtsigprocmask$", "-test.v", "-test.count=1")
	cmd.Env = append(os.Environ(), subprocessEnv+"=crash")
	out, err := cmd.CombinedOutput()
	sawSigsegv := strings.Contains(string(out), "SIGSEGV")
	t.Logf("size=0 child exit=%v; SIGSEGV observed=%v", err, sawSigsegv)
	if ctx.Err() == context.DeadlineExceeded {
		t.Fatal("size=0 child timed out")
	}
	if err == nil {
		t.Fatal("size=0 child exited successfully, want SIGSEGV crash")
	}
	if !sawSigsegv {
		t.Fatalf("size=0 child output missing SIGSEGV evidence: %v", err)
	}
}

func crashRtsigprocmask(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	var set sigset = 1 << (uint(syscall.SIGUSR1) - 1)
	rtsigprocmask(0 /* SIG_BLOCK */, &set, nil, 0)
	t.Fatal("rtsigprocmask(size=0) returned, want design crash")
}

func runSubprocess(t *testing.T, name, env string) {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "-test.run=^"+name+"$", "-test.v", "-test.count=1")
	cmd.Env = append(os.Environ(), env)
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

func rawSigprocmask(how int32, new, old *sigset, size int32) syscall.Errno {
	_, _, errno := syscall.Syscall6(syscall.SYS_RT_SIGPROCMASK, uintptr(how), uintptr(unsafe.Pointer(new)), uintptr(unsafe.Pointer(old)), uintptr(size), 0, 0)
	return errno
}

func testRtsigprocmask(t *testing.T) {
	if hackmode != 0 {
		t.Fatalf("hackmode = %d, want 0 (real syscall path)", hackmode)
	}
	if unsafe.Sizeof(sigset(0)) != 8 {
		t.Fatalf("sizeof(sigset) = %d, want 8", unsafe.Sizeof(sigset(0)))
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	const (
		sigBlock   = 0
		sigUnblock = 1
		sigSetmask = 2
		size       = 8
	)
	var orig sigset
	rtsigprocmask(sigBlock, nil, &orig, size)
	restored := false
	defer func() {
		if restored {
			return
		}
		rtsigprocmask(sigSetmask, &orig, nil, size)
	}()
	var rawOrig sigset
	if errno := rawSigprocmask(sigBlock, nil, &rawOrig, size); errno != 0 {
		t.Fatalf("raw query: %v", errno)
	}
	if rawOrig != orig {
		t.Fatalf("query mask = %#x, raw = %#x", orig, rawOrig)
	}
	bit := sigset(1) << (uint(syscall.SIGUSR1) - 1)
	blocked := orig | bit
	var prev sigset
	rtsigprocmask(sigBlock, &blocked, &prev, size)
	if prev != orig {
		t.Fatalf("SIG_BLOCK previous = %#x, want %#x", prev, orig)
	}
	var cur sigset
	rtsigprocmask(sigBlock, nil, &cur, size)
	if cur&bit == 0 || cur&^blocked != 0 {
		t.Fatalf("mask after block = %#x, want %#x (SIGUSR1 set)", cur, blocked)
	}
	var rawCur sigset
	if errno := rawSigprocmask(sigBlock, nil, &rawCur, size); errno != 0 {
		t.Fatalf("raw query blocked: %v", errno)
	}
	if rawCur != cur {
		t.Fatalf("blocked mask = %#x, raw = %#x", cur, rawCur)
	}
	var prev2 sigset
	rtsigprocmask(sigUnblock, &blocked, &prev2, size)
	if prev2&bit == 0 {
		t.Fatalf("SIG_UNBLOCK previous = %#x, want SIGUSR1 set", prev2)
	}
	var cur2 sigset
	rtsigprocmask(sigBlock, nil, &cur2, size)
	if cur2&bit != 0 {
		t.Fatalf("SIGUSR1 still blocked after SIG_UNBLOCK: mask=%#x", cur2)
	}
	// Set the exact mask via SIG_SETMASK and verify with the raw syscall.
	rtsigprocmask(sigSetmask, &orig, nil, size)
	var cur3 sigset
	rtsigprocmask(sigBlock, nil, &cur3, size)
	if cur3 != orig {
		t.Fatalf("mask after SIG_SETMASK = %#x, want %#x", cur3, orig)
	}
	var raw3 sigset
	if errno := rawSigprocmask(sigBlock, nil, &raw3, size); errno != 0 {
		t.Fatalf("raw query restored: %v", errno)
	}
	if raw3 != orig {
		t.Fatalf("restored mask = %#x, raw = %#x", orig, raw3)
	}
	restored = true
}

func BenchmarkRtsigprocmask(b *testing.B) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	var set sigset
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rtsigprocmask(0 /* SIG_BLOCK */, nil, &set, 8)
	}
	b.StopTimer()
	var cur sigset
	rtsigprocmask(0 /* SIG_BLOCK */, nil, &cur, 8)
	if cur != set {
		b.Fatalf("signal mask query changed: %#x -> %#x", set, cur)
	}
}
