//go:build amd64 && !noasm && gc

package zstd

// sequenceDecs_decodeSync_56_amd64 implements the main loop of sequenceDecs.decodeSync in x86 asm.
//
//go:noescape
func sequenceDecs_decodeSync_56_amd64(s *sequenceDecs, br *bitReader, ctx *decodeSyncAsmContext) int
