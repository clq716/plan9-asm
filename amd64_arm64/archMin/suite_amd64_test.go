//go:build linux && amd64

package variants

import "testing"
import impl_linux_golang_go_and_tango "plan9.local/amd64_arm64/archMin/linux_golang_go_and_tango"

func TestImpl_archMin_linux_golang_go_and_tango(t *testing.T) {
	impl_linux_golang_go_and_tango.Require(t)
	impl_linux_golang_go_and_tango.Check(t)
}
func BenchmarkImpl_archMin_linux_golang_go_and_tango(b *testing.B) {
	impl_linux_golang_go_and_tango.Require(b)
	impl_linux_golang_go_and_tango.Measure(b)
}
