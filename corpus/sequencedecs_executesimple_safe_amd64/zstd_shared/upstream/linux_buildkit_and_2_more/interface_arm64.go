//go:build arm64 && !appengine && !noasm && gc

package zstd

// Same as above, but with safe memcopies
//
//go:noescape
func sequenceDecs_executeSimple_safe_arm64(ctx *executeAsmContext) bool
