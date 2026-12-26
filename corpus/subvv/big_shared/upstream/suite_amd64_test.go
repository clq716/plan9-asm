//go:build linux && amd64

package variants

import "testing"
import impl_linux_cloudflare_go "plan9.local/amd64_arm64/subVV/linux_cloudflare_go"
import impl_linux_golang_go_and_tango "plan9.local/amd64_arm64/subVV/linux_golang_go_and_tango"
import impl_linux_golang_runtime_reading "plan9.local/amd64_arm64/subVV/linux_golang_runtime_reading"

func TestImpl_subVV_linux_cloudflare_go(t *testing.T) {
	impl_linux_cloudflare_go.Require(t)
	impl_linux_cloudflare_go.Check(t)
}
func BenchmarkImpl_subVV_linux_cloudflare_go(b *testing.B) {
	impl_linux_cloudflare_go.Require(b)
	impl_linux_cloudflare_go.Measure(b)
}

func TestImpl_subVV_linux_golang_go_and_tango(t *testing.T) {
	impl_linux_golang_go_and_tango.Check(t)
}

func BenchmarkImpl_subVV_linux_golang_go_and_tango(b *testing.B) {
	impl_linux_golang_go_and_tango.Measure(b)
}

func TestImpl_subVV_linux_golang_runtime_reading(t *testing.T) {
	impl_linux_golang_runtime_reading.Check(t)
}

func BenchmarkImpl_subVV_linux_golang_runtime_reading(b *testing.B) {
	impl_linux_golang_runtime_reading.Measure(b)
}
