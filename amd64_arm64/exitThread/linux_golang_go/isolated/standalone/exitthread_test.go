//go:build linux && (amd64 || arm64)

package exitthread

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

const (
	subprocessEnv = "PLAN9_ASM_EXITTHREAD_SUBPROCESS"
	sentinel      = uint32(0xdeadbeef)
)

// TestExitThread re-executes the test binary as an isolated child. The child
// mmaps a shared anonymous page, sets *wait = 0xdeadbeef, forks a strictly
// single-threaded grandchild with raw clone(SIGCHLD), and the grandchild calls
// exitThread(wait). The child asserts wait4 exit status 0 and *wait == 0.
func TestExitThread(t *testing.T) {
	if os.Getenv(subprocessEnv) != "1" {
		runSubprocess(t)
		return
	}
	testExitThread(t)
}

func runSubprocess(t *testing.T) {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "-test.run=^TestExitThread$", "-test.v", "-test.count=1")
	cmd.Env = append(os.Environ(), subprocessEnv+"=1")
	out, err := cmd.CombinedOutput()
	t.Logf("isolated child TestExitThread output:\n%s", out)
	if ctx.Err() == context.DeadlineExceeded {
		t.Fatalf("isolated child TestExitThread timed out after 30s")
	}
	if err != nil {
		t.Fatalf("isolated child TestExitThread failed: %v", err)
	}
	if !strings.Contains(string(out), "--- PASS: TestExitThread") {
		t.Fatalf("isolated child did not report PASS for TestExitThread")
	}
}

func testExitThread(t *testing.T) {
	page, err := syscall.Mmap(-1, 0, 4096, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED|syscall.MAP_ANON)
	if err != nil {
		t.Fatalf("mmap(MAP_SHARED|MAP_ANON): %v", err)
	}
	defer syscall.Munmap(page)
	wait := (*uint32)(unsafe.Pointer(&page[0]))
	*wait = sentinel
	pid := cloneAndExitThread(wait)
	if pid < 0 {
		t.Fatalf("clone(SIGCHLD) failed: errno %d", -pid)
	}
	status, err := waitExit(pid)
	if err != nil {
		t.Fatalf("wait4(grandchild pid %d): %v", pid, err)
	}
	if !status.Exited() {
		t.Fatalf("grandchild status %#x is not a normal exit", uint32(status))
	}
	if got := status.ExitStatus(); got != 0 {
		t.Fatalf("grandchild exit code = %d, want 0", got)
	}
	if got := *wait; got != 0 {
		t.Fatalf("*wait after exitThread = %#x, want 0", got)
	}
	t.Logf("exitThread: grandchild pid %d exited 0 and *wait cleared from %#x to 0", pid, sentinel)
}

// cloneAndExitThread forks a strictly single-threaded grandchild with raw
// clone(SIGCHLD). The grandchild calls the target directly (no allocation) and
// exits with SYS_exit(0) inside the target. The parent returns the grandchild
// pid, or -errno on failure.
func cloneAndExitThread(wait *uint32) int32 {
	pid, _, errno := syscall.RawSyscall6(syscall.SYS_CLONE, uintptr(syscall.SIGCHLD), 0, 0, 0, 0, 0)
	if pid == 0 {
		exitThread(wait)
		// exitThread must not return; fail distinctly if it does.
		syscall.RawSyscall(syscall.SYS_EXIT_GROUP, 97, 0, 0)
		for {
		}
	}
	if errno != 0 {
		return -int32(errno)
	}
	return int32(pid)
}

func waitExit(pid int32) (syscall.WaitStatus, error) {
	var status syscall.WaitStatus
	for {
		wpid, err := syscall.Wait4(int(pid), &status, 0, nil)
		if err == syscall.EINTR {
			continue
		}
		if err != nil {
			return 0, err
		}
		if wpid != int(pid) {
			return 0, fmt.Errorf("wait4 returned pid %d, want %d", wpid, pid)
		}
		return status, nil
	}
}
