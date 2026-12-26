//go:build linux && arm64

package variants

import "testing"
import impl_linux_gvisor_and_2_more_atomicbitops "plan9.local/amd64_arm64/compareAndSwapUint32/linux_gvisor_and_2_more_atomicbitops"

func TestImpl_compareAndSwapUint32_linux_gvisor_and_2_more_atomicbitops(t *testing.T) {
	impl_linux_gvisor_and_2_more_atomicbitops.Require(t)
	impl_linux_gvisor_and_2_more_atomicbitops.Check(t)
}
func BenchmarkImpl_compareAndSwapUint32_linux_gvisor_and_2_more_atomicbitops(b *testing.B) {
	impl_linux_gvisor_and_2_more_atomicbitops.Require(b)
	impl_linux_gvisor_and_2_more_atomicbitops.Measure(b)
}
