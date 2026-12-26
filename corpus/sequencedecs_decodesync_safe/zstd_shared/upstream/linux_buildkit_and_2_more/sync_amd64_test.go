//go:build (amd64) && !appengine && !noasm && gc

package zstd

import "testing"

func TestSequenceDecsDecodeSyncSafeAmd64(t *testing.T) {
	testZstdSyncKernel(t, "sequenceDecs_decodeSync_safe_amd64", sequenceDecs_decodeSync_safe_amd64, []string{"n-1525-lits-1498-prev-2009476-797934-2994405-win-4194304", "n-2-lits-0-prev-620601-689171-848-win-8388608"}, true)
}

func TestSequenceDecsDecodeSyncSafeBmi2(t *testing.T) {
	testZstdSyncKernel(t, "sequenceDecs_decodeSync_safe_bmi2", sequenceDecs_decodeSync_safe_bmi2, []string{"n-1525-lits-1498-prev-2009476-797934-2994405-win-4194304", "n-2-lits-0-prev-620601-689171-848-win-8388608"}, true)
}

func BenchmarkSequenceDecsDecodeSyncSafeAmd64(b *testing.B) {
	benchZstdSyncKernel(b, sequenceDecs_decodeSync_safe_amd64, "n-1525-lits-1498-prev-2009476-797934-2994405-win-4194304")
}

func BenchmarkSequenceDecsDecodeSyncSafeBmi2(b *testing.B) {
	benchZstdSyncKernel(b, sequenceDecs_decodeSync_safe_bmi2, "n-1525-lits-1498-prev-2009476-797934-2994405-win-4194304")
}
