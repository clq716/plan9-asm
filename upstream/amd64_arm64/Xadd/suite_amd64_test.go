//go:build linux && amd64

package variants

import "testing"
import impl_linux_ehoney "plan9.local/amd64_arm64/Xadd/linux_ehoney"

func TestImpl_Xadd_linux_ehoney(t *testing.T) {
	impl_linux_ehoney.Require(t)
	impl_linux_ehoney.Check(t)
}
func BenchmarkImpl_Xadd_linux_ehoney(b *testing.B) {
	impl_linux_ehoney.Require(b)
	impl_linux_ehoney.Measure(b)
}
