//go:build amd64 || arm64

// Test of raiseproc(sig): kill(getpid(), sig).
//
// Strongly observable checks:
//   - raiseproc(0) is a harmless null-signal permission check;
//   - a child process that sets SIGUSR1 to SIG_DFL and calls raiseproc(SIGUSR1)
//     is terminated by SIGUSR1 (parent checks WaitStatus.Signal());
//   - a child process that blocks SIGUSR1 and calls raiseproc(SIGUSR1) keeps
//     the signal pending (raw SYS_rt_sigpending reports the SIGUSR1 bit).
package syswr

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

const subprocessEnv = "PLAN9_RAISEPROC_SUBPROCESS"

// Kernel sigaction/sigset mirrors used only by the raw cross-check syscalls.
type testSigactiont struct {
	Handler  uintptr
	Flags    uint64
	Restorer uintptr
	Mask     uint64
}

type testSigset uint64

func TestRaiseproc(t *testing.T) {
	switch os.Getenv(subprocessEnv) {
	case "deliver":
		deliverRaiseproc(t)
		return
	case "pending":
		pendingRaiseproc(t)
		return
	}
	// Null signal: must not raise and must not crash.
	raiseproc(0)

	// Child 1: SIGUSR1 with default disposition -> the child must die with SIGUSR1.
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "-test.run=^TestRaiseproc$", "-test.v", "-test.count=1")
	cmd.Env = append(os.Environ(), subprocessEnv+"=deliver")
	out, err := cmd.CombinedOutput()
	t.Logf("deliver child output:\n%s", out)
	if ctx.Err() == context.DeadlineExceeded {
		t.Fatal("deliver child timed out")
	}
	if err == nil {
		t.Fatal("deliver child exited successfully, want SIGUSR1")
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("deliver child unexpected error: %v", err)
	}
	ws, ok := exitErr.Sys().(syscall.WaitStatus)
	if !ok || !ws.Signaled() {
		t.Fatalf("deliver child not terminated by signal: %v", err)
	}
	if ws.Signal() != syscall.SIGUSR1 {
		t.Fatalf("deliver child signal = %v, want SIGUSR1", ws.Signal())
	}

	// Child 2: blocked SIGUSR1 -> raiseproc makes it pending (raw rt_sigpending).
	runSubprocess(t, subprocessEnv+"=pending")
}

func deliverRaiseproc(t *testing.T) {
	act := testSigactiont{} // SIG_DFL
	if errno := rawRaiseprocSigaction(uintptr(syscall.SIGUSR1), &act, nil, 8); errno != 0 {
		t.Fatalf("set SIG_DFL: %v", errno)
	}
	raiseproc(uint32(syscall.SIGUSR1))
	t.Fatal("raiseproc(SIGUSR1) returned with SIG_DFL disposition")
}

func pendingRaiseproc(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	var orig testSigset
	if errno := rawRaiseprocSigprocmask(0 /* SIG_BLOCK */, nil, &orig, 8); errno != 0 {
		t.Fatalf("query mask: %v", errno)
	}
	bit := testSigset(1) << (uint(syscall.SIGUSR1) - 1)
	set := orig | bit
	if errno := rawRaiseprocSigprocmask(0 /* SIG_BLOCK */, &set, nil, 8); errno != 0 {
		t.Fatalf("block SIGUSR1: %v", errno)
	}
	raiseproc(uint32(syscall.SIGUSR1))
	var pend testSigset
	if errno := rawRaiseprocSigpending(&pend); errno != 0 {
		t.Fatalf("rt_sigpending: %v", errno)
	}
	if pend&bit == 0 {
		t.Fatalf("SIGUSR1 not pending after raiseproc: pending=%#x", uint64(pend))
	}
}

func runSubprocess(t *testing.T, env string) {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "-test.run=^TestRaiseproc$", "-test.v", "-test.count=1")
	cmd.Env = append(os.Environ(), env)
	out, err := cmd.CombinedOutput()
	t.Logf("isolated child output:\n%s", out)
	if ctx.Err() == context.DeadlineExceeded {
		t.Fatal("isolated child timed out")
	}
	if err != nil {
		t.Fatalf("isolated child failed: %v", err)
	}
	if !strings.Contains(string(out), "--- PASS: TestRaiseproc") {
		t.Fatal("isolated child did not report PASS")
	}
}

func rawRaiseprocSigaction(sig uintptr, new, old *testSigactiont, size uintptr) syscall.Errno {
	_, _, errno := syscall.Syscall6(syscall.SYS_RT_SIGACTION, sig, uintptr(unsafe.Pointer(new)), uintptr(unsafe.Pointer(old)), size, 0, 0)
	return errno
}

func rawRaiseprocSigprocmask(how int32, new, old *testSigset, size int32) syscall.Errno {
	_, _, errno := syscall.Syscall6(syscall.SYS_RT_SIGPROCMASK, uintptr(how), uintptr(unsafe.Pointer(new)), uintptr(unsafe.Pointer(old)), uintptr(size), 0, 0)
	return errno
}

func rawRaiseprocSigpending(set *testSigset) syscall.Errno {
	_, _, errno := syscall.Syscall(syscall.SYS_RT_SIGPENDING, uintptr(unsafe.Pointer(set)), 8, 0)
	return errno
}

func BenchmarkRaiseproc(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		raiseproc(0)
	}
}
