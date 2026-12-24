//go:build linux && (amd64 || arm64)

package exit

import (
	"context"
	"os"
	"os/exec"
	"strconv"
	"testing"
	"time"
)

const exitChildEnv = "PLAN9_ASM_EXIT_CHILD"

// TestExit re-executes the test binary for code 0, 7 and 42. The child calls
// the assembly exit(code), which issues SYS_exit_group and terminates the whole
// child process; the parent asserts the exact process exit code.
func TestExit(t *testing.T) {
	if v, ok := os.LookupEnv(exitChildEnv); ok {
		code, err := strconv.Atoi(v)
		if err != nil || code < 0 || code > 255 {
			os.Exit(98)
		}
		exit(int32(code))
		// exit must terminate the process; fail distinctly if it returns.
		os.Exit(97)
	}
	if hackmode != 0 {
		t.Fatalf("hackmode = %d, want 0 (real SYS_exit_group path)", hackmode)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	for _, want := range []int{0, 7, 42} {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		cmd := exec.CommandContext(ctx, exe, "-test.run=^TestExit$", "-test.count=1")
		cmd.Env = append(os.Environ(), exitChildEnv+"="+strconv.Itoa(want))
		out, runErr := cmd.CombinedOutput()
		timedOut := ctx.Err() == context.DeadlineExceeded
		cancel()
		if timedOut {
			t.Fatalf("exit(%d): child timed out after 30s\n%s", want, out)
		}
		if want == 0 {
			if runErr != nil {
				t.Fatalf("exit(0): child failed: %v\n%s", runErr, out)
			}
			t.Logf("exit(%d): child terminated with exit code 0", want)
			continue
		}
		ee, ok := runErr.(*exec.ExitError)
		if !ok {
			t.Fatalf("exit(%d): child did not terminate through exit(): %v\n%s", want, runErr, out)
		}
		if got := ee.ExitCode(); got != want {
			t.Fatalf("exit(%d): child exit code = %d\n%s", want, got, out)
		}
		t.Logf("exit(%d): child terminated with exit code %d", want, ee.ExitCode())
	}
}
