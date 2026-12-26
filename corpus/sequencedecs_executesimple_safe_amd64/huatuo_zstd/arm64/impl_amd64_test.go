//go:build plan9_record

package zstd

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: sequenceDecs_executeSimple_safe_amd64},
}
