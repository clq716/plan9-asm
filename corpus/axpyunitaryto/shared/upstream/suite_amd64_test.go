//go:build linux && amd64

package variants

import "testing"
import impl_linux_gonum_f32 "plan9.local/amd64/AxpyUnitaryTo/linux_gonum_f32"
import impl_linux_gonum_f64 "plan9.local/amd64/AxpyUnitaryTo/linux_gonum_f64"

func TestImpl_AxpyUnitaryTo_linux_gonum_f32(t *testing.T) {
	impl_linux_gonum_f32.Require(t)
	impl_linux_gonum_f32.Check(t)
}
func BenchmarkImpl_AxpyUnitaryTo_linux_gonum_f32(b *testing.B) {
	impl_linux_gonum_f32.Require(b)
	impl_linux_gonum_f32.Measure(b)
}
func TestImpl_AxpyUnitaryTo_linux_gonum_f64(t *testing.T) {
	impl_linux_gonum_f64.Require(t)
	impl_linux_gonum_f64.Check(t)
}
func BenchmarkImpl_AxpyUnitaryTo_linux_gonum_f64(b *testing.B) {
	impl_linux_gonum_f64.Require(b)
	impl_linux_gonum_f64.Measure(b)
}
