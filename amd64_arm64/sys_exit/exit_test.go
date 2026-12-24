//go:build linux && (amd64 || arm64)

// Test of sys_exit(code). SYS_exit (amd64 60 / arm64 93) terminates only the
// calling thread, so a direct call from the multithreaded Go test binary leaves
// the other runtime threads alive and the process hangs. The test re-executes
// itself as an isolated child; the child forks a strictly single-threaded
// grandchild with raw clone(SIGCHLD), the grandchild calls the assembly
// sys_exit directly with no allocation, and the child asserts the exact wait4
// exit status for codes 42, 0 and 7.
package linux_user

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"
)

const subprocessEnv = "PLAN9_ASM_SYS_EXIT_SUBPROCESS"

func TestSysExit(t *testing.T) {
	if os.Getenv(subprocessEnv) != "1" {
		runSubprocess(t)
		return
	}
	testSysExit(t)
}

func runSubprocess(t *testing.T) {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "-test.run=^TestSysExit$", "-test.v", "-test.count=1")
	cmd.Env = append(os.Environ(), subprocessEnv+"=1")
	out, err := cmd.CombinedOutput()
	t.Logf("isolated child TestSysExit output:\n%s", out)
	if ctx.Err() == context.DeadlineExceeded {
		t.Fatalf("isolated child TestSysExit timed out after 30s")
	}
	if err != nil {
		t.Fatalf("isolated child TestSysExit failed: %v", err)
	}
	if !strings.Contains(string(out), "--- PASS: TestSysExit") {
		t.Fatalf("isolated child did not report PASS for TestSysExit")
	}
}

func testSysExit(t *testing.T) {
	for _, code := range []int32{42, 0, 7} {
		pid := cloneAndSysExit(code)
		if pid < 0 {
			t.Fatalf("clone(SIGCHLD) for sys_exit(%d) failed: errno %d", code, -pid)
		}
		status, err := waitExit(pid)
		if err != nil {
			t.Fatalf("wait4(grandchild pid %d) for sys_exit(%d): %v", pid, code, err)
		}
		if !status.Exited() {
			t.Fatalf("sys_exit(%d): grandchild status %#x is not a normal exit", code, uint32(status))
		}
		if got := status.ExitStatus(); got != int(code) {
			t.Fatalf("sys_exit(%d): grandchild exit code = %d, want %d", code, got, code)
		}
		t.Logf("sys_exit(%d): grandchild pid %d exited with status %d", code, pid, status.ExitStatus())
	}
}

// cloneAndSysExit forks a strictly single-threaded grandchild with raw
// clone(SIGCHLD). The grandchild calls the target directly (no allocation) and
// exits through SYS_exit inside the target. The parent returns the grandchild
// pid, or -errno on failure.
func cloneAndSysExit(code int32) int32 {
	pid, _, errno := syscall.RawSyscall6(syscall.SYS_CLONE, uintptr(syscall.SIGCHLD), 0, 0, 0, 0, 0)
	if pid == 0 {
		sys_exit(code)
		// sys_exit must not return; fail distinctly if it does.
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
