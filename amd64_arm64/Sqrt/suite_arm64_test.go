//go:build linux && arm64

package variants

import "testing"
import impl_linux_gonum_math32 "plan9.local/amd64_arm64/Sqrt/linux_gonum_math32"
import impl_linux_biscuit_and_2_more_math "plan9.local/amd64_arm64/Sqrt/linux_biscuit_and_2_more_math"

func TestImpl_Sqrt_linux_gonum_math32(t *testing.T) {
	impl_linux_gonum_math32.Require(t)
	impl_linux_gonum_math32.Check(t)
}
func BenchmarkImpl_Sqrt_linux_gonum_math32(b *testing.B) {
	impl_linux_gonum_math32.Require(b)
	impl_linux_gonum_math32.Measure(b)
}
func TestImpl_Sqrt_linux_biscuit_and_2_more_math(t *testing.T) {
	impl_linux_biscuit_and_2_more_math.Require(t)
	impl_linux_biscuit_and_2_more_math.Check(t)
}
func BenchmarkImpl_Sqrt_linux_biscuit_and_2_more_math(b *testing.B) {
	impl_linux_biscuit_and_2_more_math.Require(b)
	impl_linux_biscuit_and_2_more_math.Measure(b)
}
