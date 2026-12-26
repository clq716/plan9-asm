//go:build linux && amd64

package variants

import "testing"
import impl_linux_cloudflare_go "plan9.local/amd64_arm64/mulAddVWW/linux_cloudflare_go"
import impl_linux_biscuit_and_golang_runtime_reading "plan9.local/amd64_arm64/mulAddVWW/linux_biscuit_and_golang_runtime_reading"
import impl_linux_golang_go_and_tango "plan9.local/amd64_arm64/mulAddVWW/linux_golang_go_and_tango"

func TestImpl_mulAddVWW_linux_cloudflare_go(t *testing.T) {
	impl_linux_cloudflare_go.Require(t)
	impl_linux_cloudflare_go.Check(t)
}
func BenchmarkImpl_mulAddVWW_linux_cloudflare_go(b *testing.B) {
	impl_linux_cloudflare_go.Require(b)
	impl_linux_cloudflare_go.Measure(b)
}

func TestImpl_mulAddVWW_linux_biscuit_and_golang_runtime_reading(t *testing.T) {
	impl_linux_biscuit_and_golang_runtime_reading.Check(t)
}

func BenchmarkImpl_mulAddVWW_linux_biscuit_and_golang_runtime_reading(b *testing.B) {
	impl_linux_biscuit_and_golang_runtime_reading.Measure(b)
}

func TestImpl_mulAddVWW_linux_golang_go_and_tango(t *testing.T) {
	impl_linux_golang_go_and_tango.Check(t)
}

func BenchmarkImpl_mulAddVWW_linux_golang_go_and_tango(b *testing.B) {
	impl_linux_golang_go_and_tango.Measure(b)
}
