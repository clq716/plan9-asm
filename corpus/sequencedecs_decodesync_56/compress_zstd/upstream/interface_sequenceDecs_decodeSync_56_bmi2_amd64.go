//go:build amd64 && !noasm && gc

package zstd

// sequenceDecs_decodeSync_56_bmi2 implements the main loop of sequenceDecs.decodeSync in x86 asm with BMI2 extensions.
//
//go:noescape
func sequenceDecs_decodeSync_56_bmi2(s *sequenceDecs, br *bitReader, ctx *decodeSyncAsmContext) int
