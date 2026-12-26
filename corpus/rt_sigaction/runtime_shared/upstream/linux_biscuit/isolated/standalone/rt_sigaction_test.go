package target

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

const subprocessEnv = "PLAN9_ASM_SUBPROCESS"

func TestRtSigaction(t *testing.T) {
	if os.Getenv(subprocessEnv) == "1" {
		testRtSigaction(t)
		return
	}
	runSubprocess(t, "TestRtSigaction", subprocessEnv+"=1")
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

func rawRtSigaction(sig uintptr, new, old *sigactiont, size uintptr) syscall.Errno {
	_, _, errno := syscall.Syscall6(syscall.SYS_RT_SIGACTION, sig, uintptr(unsafe.Pointer(new)), uintptr(unsafe.Pointer(old)), size, 0, 0)
	return errno
}

func testRtSigaction(t *testing.T) {
	if hackmode != 0 {
		t.Fatalf("hackmode = %d, want 0 (real syscall path)", hackmode)
	}
	var sa sigactiont
	if unsafe.Sizeof(sa) != 32 {
		t.Fatalf("sizeof(sigactiont) = %d, want 32", unsafe.Sizeof(sa))
	}
	if unsafe.Offsetof(sa.Handler) != 0 || unsafe.Offsetof(sa.Flags) != 8 || unsafe.Offsetof(sa.Restorer) != 16 || unsafe.Offsetof(sa.Mask) != 24 {
		t.Fatalf("sigactiont offsets = %d,%d,%d,%d, want 0,8,16,24",
			unsafe.Offsetof(sa.Handler), unsafe.Offsetof(sa.Flags), unsafe.Offsetof(sa.Restorer), unsafe.Offsetof(sa.Mask))
	}
	sig := uintptr(syscall.SIGUSR1)
	var orig sigactiont
	if got := rt_sigaction(sig, nil, &orig, 8); got != 0 {
		t.Fatalf("query SIGUSR1 = %d, want 0", got)
	}
	restored := false
	defer func() {
		if restored {
			return
		}
		if got := rt_sigaction(sig, &orig, nil, 8); got != 0 {
			t.Errorf("restore SIGUSR1 = %d, want 0", got)
		}
	}()

	// Invalid sigset sizes must be rejected with -EINVAL (proves the size arg
	// reaches the fourth syscall register).
	for _, size := range []uintptr{0, 16, 32, 128} {
		if got := rt_sigaction(sig, nil, &orig, size); got != -int32(syscall.EINVAL) {
			t.Fatalf("rt_sigaction(size=%d) = %d, want %d", size, got, -int32(syscall.EINVAL))
		}
	}

	// Set SIG_IGN through the target.
	ign := sigactiont{Handler: 1}
	var prev sigactiont
	if got := rt_sigaction(sig, &ign, &prev, 8); got != 0 {
		t.Fatalf("set SIG_IGN = %d, want 0", got)
	}
	if prev.Handler != orig.Handler || prev.Flags != orig.Flags || prev.Restorer != orig.Restorer || prev.Mask != orig.Mask {
		t.Fatalf("set SIG_IGN previous = %+v, want %+v", prev, orig)
	}
	var cur sigactiont
	if got := rt_sigaction(sig, nil, &cur, 8); got != 0 {
		t.Fatalf("query after SIG_IGN = %d, want 0", got)
	}
	if cur.Handler != 1 {
		t.Fatalf("handler after SIG_IGN = %#x, want 1", cur.Handler)
	}
	// Cross-check with an independent raw rt_sigaction query.
	var raw sigactiont
	if errno := rawRtSigaction(sig, nil, &raw, 8); errno != 0 {
		t.Fatalf("raw query after SIG_IGN: %v", errno)
	}
	if raw.Handler != 1 || raw.Flags != cur.Flags || raw.Mask != cur.Mask {
		t.Fatalf("raw query = %+v, target = %+v", raw, cur)
	}

	// Set SIG_DFL and cross-check.
	dfl := sigactiont{}
	if got := rt_sigaction(sig, &dfl, nil, 8); got != 0 {
		t.Fatalf("set SIG_DFL = %d, want 0", got)
	}
	if got := rt_sigaction(sig, nil, &cur, 8); got != 0 {
		t.Fatalf("query after SIG_DFL = %d, want 0", got)
	}
	if cur.Handler != 0 {
		t.Fatalf("handler after SIG_DFL = %#x, want 0", cur.Handler)
	}
	if errno := rawRtSigaction(sig, nil, &raw, 8); errno != 0 {
		t.Fatalf("raw query after SIG_DFL: %v", errno)
	}
	if raw.Handler != 0 {
		t.Fatalf("raw handler after SIG_DFL = %#x, want 0", raw.Handler)
	}

	// Restore the original disposition and verify.
	if got := rt_sigaction(sig, &orig, nil, 8); got != 0 {
		t.Fatalf("restore = %d, want 0", got)
	}
	restored = true
	var after sigactiont
	if got := rt_sigaction(sig, nil, &after, 8); got != 0 {
		t.Fatalf("query after restore = %d, want 0", got)
	}
	if after.Handler != orig.Handler || after.Flags != orig.Flags || after.Restorer != orig.Restorer || after.Mask != orig.Mask {
		t.Fatalf("restored = %+v, want %+v", after, orig)
	}
}

func BenchmarkRtSigaction(b *testing.B) {
	sig := uintptr(syscall.SIGUSR1)
	var old sigactiont
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if got := rt_sigaction(sig, nil, &old, 8); got != 0 {
			b.Fatalf("rt_sigaction query = %d, want 0", got)
		}
	}
}
