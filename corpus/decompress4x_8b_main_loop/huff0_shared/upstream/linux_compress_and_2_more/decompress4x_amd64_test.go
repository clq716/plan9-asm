//go:build amd64 && !appengine && !noasm && gc

package huff0

import (
	"math/rand"
	"os"
	"strings"
	"testing"
	"time"
)

func TestD4x8CMainLoop(t *testing.T) {
	checkContextLayout(t)
	rng := rand.New(rand.NewSource(740))
	for _, streamLen := range []int{64, 200, 1000} {
		ctx, out, _ := setup(rng, 8, 7, 6, 0x5a, streamLen)
		decompress4x_8b_main_loop_amd64(ctx)
		checkResult(t, "amd64", ctx, out, 0x5a)

		// bmi2 twin must produce identical results
		ctx2, out2, _ := setup(rng, 8, 7, 6, 0x5a, streamLen)
		decompress4x_8b_main_loop_bmi2(ctx2)
		checkResult(t, "bmi2", ctx2, out2, 0x5a)
		if ctx.decoded != ctx2.decoded {
			t.Fatalf("streamLen=%d: amd64 decoded=%d bmi2 decoded=%d", streamLen, ctx.decoded, ctx2.decoded)
		}
		// per-stream content equality already verified inside checkResult
	}
}

func TestD4x8CTableByteVariants(t *testing.T) {
	rng := rand.New(rand.NewSource(741))
	for _, tb := range []byte{0x00, 0x01, 0x80, 0xff} {
		ctx, out, _ := setup(rng, 8, 7, 6, tb, 128)
		decompress4x_8b_main_loop_amd64(ctx)
		checkResult(t, "byte", ctx, out, tb)
	}
}

func hasBMI2() bool {
	data, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return false
	}
	return strings.Contains(string(data), " bmi2 ")
}

func TestD4x8CBmi2Flagged(t *testing.T) {
	if !hasBMI2() {
		t.Skip("CPU without BMI2; bmi2 kernel requires hardware support")
	}
	rng := rand.New(rand.NewSource(742))
	ctx, out, _ := setup(rng, 8, 7, 6, 0x77, 300)
	done := make(chan struct{})
	go func() { decompress4x_8b_main_loop_bmi2(ctx); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatalf("bmi2 kernel did not return within 5s on this input (hang, see results CSV)")
	}
	checkResult(t, "bmi2-flag", ctx, out, 0x77)
}

func BenchmarkD4x8CAmd64(b *testing.B) { benchmarkD4x8C(b, decompress4x_8b_main_loop_amd64) }
func BenchmarkD4x8CBmi2(b *testing.B)  { benchmarkD4x8C(b, decompress4x_8b_main_loop_bmi2) }
