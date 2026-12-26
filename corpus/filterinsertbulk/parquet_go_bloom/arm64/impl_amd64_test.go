//go:build plan9_record

package bloom

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "generic", Enable: func() { hasAVX2 = false }, Fn: filterInsertBulk},
	{Name: "avx2", Need: "avx2", Enable: func() { hasAVX2 = true }, Fn: filterInsertBulk},
}
