//go:build arm64 && !appengine && !noasm && gc

package huff0

import (
	"testing"
)

// TestD4x8bArm64 runs the real upstream 4X samples and boundary cases
// through decompress4x_8b_main_loop_arm64, restoring reader state and
// verifying the complete plaintext.
func TestD4x8bArm64(t *testing.T) {
	kernelSuite(t, "decompress4x_8b_main_loop_arm64", decompress4x_8b_main_loop_arm64)
}

func BenchmarkD4x8bArm64(b *testing.B) { benchKernel(b, decompress4x_8b_main_loop_arm64) }
