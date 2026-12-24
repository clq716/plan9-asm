//go:build linux && amd64

package variants

import "testing"
import impl_linux_gonum_f64 "plan9.local/amd64/L1Dist/linux_gonum_f64"

func TestImpl_L1Dist_linux_gonum_f64(t *testing.T) {
	impl_linux_gonum_f64.Require(t)
	impl_linux_gonum_f64.Check(t)
}
func BenchmarkImpl_L1Dist_linux_gonum_f64(b *testing.B) {
	impl_linux_gonum_f64.Require(b)
	impl_linux_gonum_f64.Measure(b)
}
