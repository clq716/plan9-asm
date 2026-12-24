//go:build linux && arm64

package variants

import "testing"
import impl_linux_cloudflare_go "plan9.local/amd64_arm64/addVW/linux_cloudflare_go"
import impl_linux_golang_runtime_reading "plan9.local/amd64_arm64/addVW/linux_golang_runtime_reading"
import impl_linux_biscuit "plan9.local/amd64_arm64/addVW/linux_biscuit"

func TestImpl_addVW_linux_cloudflare_go(t *testing.T) {
	impl_linux_cloudflare_go.Require(t)
	impl_linux_cloudflare_go.Check(t)
}
func BenchmarkImpl_addVW_linux_cloudflare_go(b *testing.B) {
	impl_linux_cloudflare_go.Require(b)
	impl_linux_cloudflare_go.Measure(b)
}
func TestImpl_addVW_linux_golang_runtime_reading(t *testing.T) {
	impl_linux_golang_runtime_reading.Require(t)
	impl_linux_golang_runtime_reading.Check(t)
}
func BenchmarkImpl_addVW_linux_golang_runtime_reading(b *testing.B) {
	impl_linux_golang_runtime_reading.Require(b)
	impl_linux_golang_runtime_reading.Measure(b)
}
func TestImpl_addVW_linux_biscuit(t *testing.T) {
	impl_linux_biscuit.Require(t)
	impl_linux_biscuit.Check(t)
}
func BenchmarkImpl_addVW_linux_biscuit(b *testing.B) {
	impl_linux_biscuit.Require(b)
	impl_linux_biscuit.Measure(b)
}
