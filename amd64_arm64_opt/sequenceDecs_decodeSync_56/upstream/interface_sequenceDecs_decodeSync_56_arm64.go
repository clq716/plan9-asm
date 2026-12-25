//go:build arm64 && !noasm && gc

package zstd

// sequenceDecs_decodeSync_56_arm64 implements the main loop of sequenceDecs.decodeSync in arm64 asm.
//
//go:noescape
func sequenceDecs_decodeSync_56_arm64(s *sequenceDecs, br *bitReader, ctx *decodeSyncAsmContext) int
