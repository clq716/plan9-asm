//go:build amd64 && !noasm && gc

package zstd

import "testing"

func TestSequenceDecsDecodeSync56Amd64(t *testing.T) {
	runSeqDecSuite(t, sequenceDecs_decodeSync_56_amd64, asmOpts{secondFill: false, slack: 32, clampTempZero: false})
}

func TestSequenceDecsDecodeSync56Bmi2(t *testing.T) {
	runSeqDecSuite(t, sequenceDecs_decodeSync_56_bmi2, asmOpts{secondFill: false, slack: 32, clampTempZero: false})
}

func BenchmarkSequenceDecsDecodeSync56Amd64(b *testing.B) {
	benchSeqDec(b, sequenceDecs_decodeSync_56_amd64, asmOpts{secondFill: false, slack: 32, clampTempZero: false})
}

func BenchmarkSequenceDecsDecodeSync56Bmi2(b *testing.B) {
	benchSeqDec(b, sequenceDecs_decodeSync_56_bmi2, asmOpts{secondFill: false, slack: 32, clampTempZero: false})
}
