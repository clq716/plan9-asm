//go:build linux && amd64

package variants

import "testing"
import impl_linux_cloudflare_go "plan9.local/amd64_arm64/shrVU/linux_cloudflare_go"
import impl_linux_biscuit "plan9.local/amd64_arm64/shrVU/linux_biscuit"

func TestImpl_shrVU_linux_cloudflare_go(t *testing.T) {
	impl_linux_cloudflare_go.Require(t)
	impl_linux_cloudflare_go.Check(t)
}
func BenchmarkImpl_shrVU_linux_cloudflare_go(b *testing.B) {
	impl_linux_cloudflare_go.Require(b)
	impl_linux_cloudflare_go.Measure(b)
}

func TestImpl_shrVU_linux_biscuit(t *testing.T) {
	impl_linux_biscuit.Check(t)
}

func BenchmarkImpl_shrVU_linux_biscuit(b *testing.B) {
	impl_linux_biscuit.Measure(b)
}
