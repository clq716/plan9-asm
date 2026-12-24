//go:build amd64 && !appengine && !noasm && gc

package zstd

import "testing"

func TestSequenceDecsDecode56Amd64(t *testing.T) {
	testZstdDecodeKernel(t, "sequenceDecs_decode_56_amd64", sequenceDecs_decode_56_amd64, "n-1525-lits-1498-prev-2009476-797934-2994405-win-4194304", true)
}

func TestSequenceDecsDecode56Bmi2(t *testing.T) {
	testZstdDecodeKernel(t, "sequenceDecs_decode_56_bmi2", sequenceDecs_decode_56_bmi2, "n-1525-lits-1498-prev-2009476-797934-2994405-win-4194304", true)
}
func BenchmarkSequenceDecsDecode56Amd64(b *testing.B) {
	benchZstdDecodeKernel(b, sequenceDecs_decode_56_amd64, "n-1525-lits-1498-prev-2009476-797934-2994405-win-4194304")
}

func BenchmarkSequenceDecsDecode56Bmi2(b *testing.B) {
	benchZstdDecodeKernel(b, sequenceDecs_decode_56_bmi2, "n-1525-lits-1498-prev-2009476-797934-2994405-win-4194304")
}
