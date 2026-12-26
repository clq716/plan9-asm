//go:build linux && amd64

package variants

import "testing"
import impl_linux_snappy_and_huatuo "plan9.local/amd64_arm64/emitCopy/linux_snappy_and_huatuo"
import impl_linux_compress_s2 "plan9.local/amd64_arm64/emitCopy/linux_compress_s2"

func TestImpl_emitCopy_linux_snappy_and_huatuo(t *testing.T) {
	impl_linux_snappy_and_huatuo.Require(t)
	impl_linux_snappy_and_huatuo.Check(t)
}
func BenchmarkImpl_emitCopy_linux_snappy_and_huatuo(b *testing.B) {
	impl_linux_snappy_and_huatuo.Require(b)
	impl_linux_snappy_and_huatuo.Measure(b)
}
func TestImpl_emitCopy_linux_compress_s2(t *testing.T) {
	impl_linux_compress_s2.Require(t)
	impl_linux_compress_s2.Check(t)
}
func BenchmarkImpl_emitCopy_linux_compress_s2(b *testing.B) {
	impl_linux_compress_s2.Require(b)
	impl_linux_compress_s2.Measure(b)
}
