//go:build linux && amd64

package variants

import "testing"
import impl_linux_asm "plan9.local/amd64/ValidString/linux_asm"

func TestImpl_ValidString_linux_asm(t *testing.T) {
	impl_linux_asm.Require(t)
	impl_linux_asm.Check(t)
}
func BenchmarkImpl_ValidString_linux_asm(b *testing.B) {
	impl_linux_asm.Require(b)
	impl_linux_asm.Measure(b)
}
