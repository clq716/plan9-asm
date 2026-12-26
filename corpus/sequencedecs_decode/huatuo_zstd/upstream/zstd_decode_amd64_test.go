//go:build amd64 && !appengine && !noasm && gc

package zstd

import "testing"

func TestSequenceDecsDecodeAmd64(t *testing.T) {
	testZstdDecodeKernel(t, "sequenceDecs_decode_amd64", sequenceDecs_decode_amd64, "n-3478-lits-3628-prev-895243-2104056-2119329-win-4194304", false)
}

func TestSequenceDecsDecodeBmi2(t *testing.T) {
	testZstdDecodeKernel(t, "sequenceDecs_decode_bmi2", sequenceDecs_decode_bmi2, "n-3478-lits-3628-prev-895243-2104056-2119329-win-4194304", false)
}
func BenchmarkSequenceDecsDecodeAmd64(b *testing.B) {
	benchZstdDecodeKernel(b, sequenceDecs_decode_amd64, "n-3478-lits-3628-prev-895243-2104056-2119329-win-4194304")
}

func BenchmarkSequenceDecsDecodeBmi2(b *testing.B) {
	benchZstdDecodeKernel(b, sequenceDecs_decode_bmi2, "n-3478-lits-3628-prev-895243-2104056-2119329-win-4194304")
}
