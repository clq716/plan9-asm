//go:build arm64 && !appengine && !noasm && gc

package huff0

import (
	"math/rand"
	"testing"
)

// TestD4x8bArm64 exercises the ARM64 8b kernel over multiple stream lengths
// and table bytes; checkResult verifies decoded output and restore() state.
func TestD4x8bArm64(t *testing.T) {
	checkContextLayout(t)
	t.Run("MultiLen", func(t *testing.T) {
		rng := rand.New(rand.NewSource(740))
		for _, streamLen := range []int{64, 200, 1000} {
			ctx, out, _ := setup(rng, 8, 7, 6, 0x5a, streamLen)
			decompress4x_8b_main_loop_arm64(ctx)
			checkResult(t, "arm64", ctx, out, 0x5a)
		}
	})
	t.Run("TableByteVariants", func(t *testing.T) {
		rng := rand.New(rand.NewSource(741))
		for _, tb := range []byte{0x00, 0x01, 0x80, 0xff} {
			ctx, out, _ := setup(rng, 8, 7, 6, tb, 128)
			decompress4x_8b_main_loop_arm64(ctx)
			checkResult(t, "byte", ctx, out, tb)
		}
	})
}

func BenchmarkD4x8bArm64(b *testing.B) { benchmarkD4x8C(b, decompress4x_8b_main_loop_arm64) }
