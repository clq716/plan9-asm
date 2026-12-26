//go:build linux && amd64

package variants

import "testing"
import impl_linux_golang_go "plan9.local/amd64/archHypot/linux_golang_go"

func TestImpl_archHypot_linux_golang_go(t *testing.T) {
	impl_linux_golang_go.Require(t)
	impl_linux_golang_go.Check(t)
}
func BenchmarkImpl_archHypot_linux_golang_go(b *testing.B) {
	impl_linux_golang_go.Require(b)
	impl_linux_golang_go.Measure(b)
}
