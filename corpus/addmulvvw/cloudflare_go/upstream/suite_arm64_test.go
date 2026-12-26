//go:build linux && arm64

package variants

import "testing"
import impl_linux_cloudflare_go "plan9.local/amd64_arm64/addMulVVW/linux_cloudflare_go"

func TestImpl_addMulVVW_linux_cloudflare_go(t *testing.T) {
	impl_linux_cloudflare_go.Require(t)
	impl_linux_cloudflare_go.Check(t)
}
func BenchmarkImpl_addMulVVW_linux_cloudflare_go(b *testing.B) {
	impl_linux_cloudflare_go.Require(b)
	impl_linux_cloudflare_go.Measure(b)
}
