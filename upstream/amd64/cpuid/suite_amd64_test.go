//go:build linux && amd64

package variants

import "testing"
import impl_linux_dcrd_cpufeat "plan9.local/amd64/cpuid/linux_dcrd_cpufeat"

func TestImpl_cpuid_linux_dcrd_cpufeat(t *testing.T) {
	impl_linux_dcrd_cpufeat.Require(t)
	impl_linux_dcrd_cpufeat.Check(t)
}
func BenchmarkImpl_cpuid_linux_dcrd_cpufeat(b *testing.B) {
	impl_linux_dcrd_cpufeat.Require(b)
	impl_linux_dcrd_cpufeat.Measure(b)
}
