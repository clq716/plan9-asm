//go:build (arm64) && !appengine && !noasm && gc

package zstd

import "testing"

func TestSequenceDecsDecodeSyncSafeArm64(t *testing.T) {
	testZstdSyncKernel(t, "sequenceDecs_decodeSync_safe_arm64", sequenceDecs_decodeSync_safe_arm64, []string{"n-1525-lits-1498-prev-2009476-797934-2994405-win-4194304", "n-2-lits-0-prev-620601-689171-848-win-8388608"}, true)
}

func BenchmarkSequenceDecsDecodeSyncSafeArm64(b *testing.B) {
	benchZstdSyncKernel(b, sequenceDecs_decodeSync_safe_arm64, "n-1525-lits-1498-prev-2009476-797934-2994405-win-4194304")
}
