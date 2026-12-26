//go:build linux && amd64

package runtime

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
	sigUsr1       = 10
	sigDfl        = 0
	sigIgn        = 1
	// sigSetSize is the Linux kernel sizeof(sigset_t) on amd64. rt_sigaction
	// rejects any other value with -EINVAL; the upstream declaration passes it
	// as the fourth argument.
	sigSetSize = 8
)

func TestSysSigaction(t *testing.T) {
	if os.Getenv(subprocessEnv) != "1" {
		runSubprocess(t, "TestSysSigaction")
		return
	}
	testSysSigaction(t)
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

func oracleRtSigaction(sig uintptr, newp, oldp *sigactiont) int32 {
	var np, op uintptr
	if newp != nil {
		np = uintptr(unsafe.Pointer(newp))
	}
	if oldp != nil {
		op = uintptr(unsafe.Pointer(oldp))
	}
	r, _, errno := syscall.Syscall6(syscall.SYS_RT_SIGACTION, sig, np, op, sigSetSize, 0, 0)
	if errno != 0 {
		return -int32(errno)
	}
	return int32(r)
}

func testSysSigaction(t *testing.T) {
	// Kernel rt_sigaction ABI layout: handler, flags, restorer, sigset_t (8 bytes).
	var s sigactiont
	if got := unsafe.Sizeof(s); got != 32 {
		t.Fatalf("unsafe.Sizeof(sigactiont) = %d, want 32", got)
	}
	if unsafe.Offsetof(s.handler) != 0 || unsafe.Offsetof(s.flags) != 8 ||
		unsafe.Offsetof(s.restorer) != 16 || unsafe.Offsetof(s.mask) != 24 {
		t.Fatalf("sigactiont offsets = %d,%d,%d,%d, want 0,8,16,24",
			unsafe.Offsetof(s.handler), unsafe.Offsetof(s.flags),
			unsafe.Offsetof(s.restorer), unsafe.Offsetof(s.mask))
	}

	// Wrong sigsetsize must be rejected with -EINVAL; this proves the size
	// argument reaches R10 and is not ignored by the entry.
	var old sigactiont
	for _, bad := range []uintptr{0, 16, 32, 128} {
		if got := sysSigaction(sigUsr1, nil, &old, bad); got != -int32(syscall.EINVAL) {
			t.Fatalf("sysSigaction(size=%d) = %d, want -EINVAL (%d)", bad, got, -int32(syscall.EINVAL))
		}
	}

	// Query path cross-checked against an independent raw rt_sigaction call.
	var fromAsm, fromOracle sigactiont
	if got := sysSigaction(sigUsr1, nil, &fromAsm, sigSetSize); got != 0 {
		t.Fatalf("sysSigaction query = %d, want 0", got)
	}
	if got := oracleRtSigaction(sigUsr1, nil, &fromOracle); got != 0 {
		t.Fatalf("oracle rt_sigaction query = %d, want 0", got)
	}
	if fromAsm != fromOracle {
		t.Fatalf("query mismatch: asm=%+v oracle=%+v", fromAsm, fromOracle)
	}

	// Set SIG_IGN through the assembly entry, read back through both paths.
	ign := sigactiont{handler: sigIgn}
	if got := sysSigaction(sigUsr1, &ign, nil, sigSetSize); got != 0 {
		t.Fatalf("set SIG_IGN = %d, want 0", got)
	}
	var back, oracleBack sigactiont
	if got := sysSigaction(sigUsr1, nil, &back, sigSetSize); got != 0 {
		t.Fatalf("query SIG_IGN = %d, want 0", got)
	}
	if back.handler != sigIgn || back.flags != 0 || back.mask != 0 {
		t.Fatalf("after SIG_IGN asm query = %+v, want handler=1 flags=0 mask=0", back)
	}
	if got := oracleRtSigaction(sigUsr1, nil, &oracleBack); got != 0 || oracleBack != back {
		t.Fatalf("oracle after SIG_IGN = (%d, %+v), asm = %+v", got, oracleBack, back)
	}

	// Restore the pre-test action and verify it is back exactly.
	if got := sysSigaction(sigUsr1, &fromAsm, nil, sigSetSize); got != 0 {
		t.Fatalf("restore original = %d, want 0", got)
	}
	var restored sigactiont
	if got := sysSigaction(sigUsr1, nil, &restored, sigSetSize); got != 0 {
		t.Fatalf("query restored = %d, want 0", got)
	}
	if restored.handler != fromAsm.handler || restored.flags != fromAsm.flags ||
		restored.restorer != fromAsm.restorer || restored.mask != fromAsm.mask {
		t.Fatalf("restored %+v, want original %+v", restored, fromAsm)
	}

	// SIG_DFL round-trip through the entry, then restore once more.
	dfl := sigactiont{handler: sigDfl}
	if got := sysSigaction(sigUsr1, &dfl, nil, sigSetSize); got != 0 {
		t.Fatalf("set SIG_DFL = %d, want 0", got)
	}
	if got := sysSigaction(sigUsr1, nil, &back, sigSetSize); got != 0 || back.handler != sigDfl {
		t.Fatalf("query SIG_DFL = (%d, %+v), want handler 0", got, back)
	}
	if got := sysSigaction(sigUsr1, &fromAsm, nil, sigSetSize); got != 0 {
		t.Fatalf("final restore = %d, want 0", got)
	}
	if got := sysSigaction(sigUsr1, nil, &restored, sigSetSize); got != 0 || restored != fromAsm {
		t.Fatalf("final restored = (%d, %+v), want %+v", got, restored, fromAsm)
	}
}

func BenchmarkSysSigaction(b *testing.B) {
	// Query only (new == nil): no signal disposition is changed.
	var old sigactiont
	b.ReportAllocs()
	b.ResetTimer()
	var ret int32
	for i := 0; i < b.N; i++ {
		ret = sysSigaction(sigUsr1, nil, &old, sigSetSize)
	}
	b.StopTimer()
	if ret != 0 {
		b.Fatalf("sysSigaction query = %d, want 0", ret)
	}
}
