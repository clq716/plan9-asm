//go:build amd64 && !noasm && gc

package zstd

import "testing"

func TestSequenceDecsDecodeSyncAmd64(t *testing.T) {
	runSeqDecSuite(t, sequenceDecs_decodeSync_amd64, asmOpts{secondFill: true, slack: 32, clampTempZero: false})
}

func TestSequenceDecsDecodeSyncBmi2(t *testing.T) {
	runSeqDecSuite(t, sequenceDecs_decodeSync_bmi2, asmOpts{secondFill: true, slack: 32, clampTempZero: false})
}

func BenchmarkSequenceDecsDecodeSyncAmd64(b *testing.B) {
	benchSeqDec(b, sequenceDecs_decodeSync_amd64, asmOpts{secondFill: true, slack: 32, clampTempZero: false})
}

func BenchmarkSequenceDecsDecodeSyncBmi2(b *testing.B) {
	benchSeqDec(b, sequenceDecs_decodeSync_bmi2, asmOpts{secondFill: true, slack: 32, clampTempZero: false})
}
