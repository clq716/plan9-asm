//go:build linux && amd64

package variants

import "testing"
import impl_linux_tango "plan9.local/amd64_arm64/archFloor/linux_tango"

func TestImpl_archFloor_linux_tango(t *testing.T) {
	impl_linux_tango.Require(t)
	impl_linux_tango.Check(t)
}
func BenchmarkImpl_archFloor_linux_tango(b *testing.B) {
	impl_linux_tango.Require(b)
	impl_linux_tango.Measure(b)
}
