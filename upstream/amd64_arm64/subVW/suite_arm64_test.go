//go:build linux && arm64

package variants

import "testing"
import impl_linux_biscuit "plan9.local/amd64_arm64/subVW/linux_biscuit"
import impl_linux_cloudflare_go "plan9.local/amd64_arm64/subVW/linux_cloudflare_go"
import impl_linux_golang_runtime_reading "plan9.local/amd64_arm64/subVW/linux_golang_runtime_reading"

func TestImpl_subVW_linux_biscuit(t *testing.T) {
	impl_linux_biscuit.Require(t)
	impl_linux_biscuit.Check(t)
}
func BenchmarkImpl_subVW_linux_biscuit(b *testing.B) {
	impl_linux_biscuit.Require(b)
	impl_linux_biscuit.Measure(b)
}
func TestImpl_subVW_linux_cloudflare_go(t *testing.T) {
	impl_linux_cloudflare_go.Require(t)
	impl_linux_cloudflare_go.Check(t)
}
func BenchmarkImpl_subVW_linux_cloudflare_go(b *testing.B) {
	impl_linux_cloudflare_go.Require(b)
	impl_linux_cloudflare_go.Measure(b)
}

func TestImpl_subVW_linux_golang_runtime_reading(t *testing.T) {
	impl_linux_golang_runtime_reading.Check(t)
}

func BenchmarkImpl_subVW_linux_golang_runtime_reading(b *testing.B) {
	impl_linux_golang_runtime_reading.Measure(b)
}
