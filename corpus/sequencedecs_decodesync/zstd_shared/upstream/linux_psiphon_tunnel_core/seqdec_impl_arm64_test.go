//go:build arm64 && !noasm && gc

package zstd

import "testing"

func TestSequenceDecsDecodeSyncArm64(t *testing.T) {
	runSeqDecSuite(t, sequenceDecs_decodeSync_arm64, asmOpts{secondFill: true, slack: 16, clampTempZero: true})
}

func BenchmarkSequenceDecsDecodeSyncArm64(b *testing.B) {
	benchSeqDec(b, sequenceDecs_decodeSync_arm64, asmOpts{secondFill: true, slack: 16, clampTempZero: true})
}
