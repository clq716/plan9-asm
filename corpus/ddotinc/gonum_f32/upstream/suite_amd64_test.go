//go:build linux && amd64

package variants

import "testing"
import impl_linux_gonum_f32 "plan9.local/amd64/DdotInc/linux_gonum_f32"

func TestImpl_DdotInc_linux_gonum_f32(t *testing.T) {
	impl_linux_gonum_f32.Require(t)
	impl_linux_gonum_f32.Check(t)
}
func BenchmarkImpl_DdotInc_linux_gonum_f32(b *testing.B) {
	impl_linux_gonum_f32.Require(b)
	impl_linux_gonum_f32.Measure(b)
}
