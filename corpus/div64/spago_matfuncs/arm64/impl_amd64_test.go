//go:build plan9_record

package matfuncs

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx", Need: "avx", Fn: DivAVX64},
	{Name: "sse", Fn: DivSSE64},
}
