//go:build amd64 && !appengine && !noasm && gc

package zstd

import "testing"

func TestSequenceDecsExecuteSimpleSafeAmd64(t *testing.T) {
	testZstdExecKernel(t, "sequenceDecs_executeSimple_safe_amd64", sequenceDecs_executeSimple_safe_amd64)
}

func BenchmarkSequenceDecsExecuteSimpleSafeAmd64(b *testing.B) {
	benchZstdExecKernel(b, sequenceDecs_executeSimple_safe_amd64)
}
