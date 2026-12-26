//go:build arm64 && !noasm && gc

package zstd

import "testing"

func TestSequenceDecsDecodeSync56Arm64(t *testing.T) {
	runSeqDecSuite(t, sequenceDecs_decodeSync_56_arm64, asmOpts{secondFill: false, slack: 32, clampTempZero: false})
}

func BenchmarkSequenceDecsDecodeSync56Arm64(b *testing.B) {
	benchSeqDec(b, sequenceDecs_decodeSync_56_arm64, asmOpts{secondFill: false, slack: 32, clampTempZero: false})
}
