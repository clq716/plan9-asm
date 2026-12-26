//go:build plan9_record

package zstd

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: sequenceDecs_decodeSync_safe_amd64},
	{Name: "bmi2", Need: "bmi1 bmi2", Fn: sequenceDecs_decodeSync_safe_bmi2},
}
