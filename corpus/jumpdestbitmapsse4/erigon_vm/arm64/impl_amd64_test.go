//go:build plan9_record

package vm

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{{Name: "sse4.1", Need: "sse4_1 ssse3", Fn: jumpdestBitmapSSE4}}
