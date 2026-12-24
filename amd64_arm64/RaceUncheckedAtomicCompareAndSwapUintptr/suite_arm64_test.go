//go:build linux && arm64 && race

package variants

import "testing"
import impl_linux_gvisor_and_clash_legacy "plan9.local/amd64_arm64/RaceUncheckedAtomicCompareAndSwapUintptr/linux_gvisor_and_clash_legacy"

func TestImpl_RaceUncheckedAtomicCompareAndSwapUintptr_linux_gvisor_and_clash_legacy(t *testing.T) {
	impl_linux_gvisor_and_clash_legacy.Require(t)
	impl_linux_gvisor_and_clash_legacy.Check(t)
}
func BenchmarkImpl_RaceUncheckedAtomicCompareAndSwapUintptr_linux_gvisor_and_clash_legacy(b *testing.B) {
	impl_linux_gvisor_and_clash_legacy.Require(b)
	impl_linux_gvisor_and_clash_legacy.Measure(b)
}
