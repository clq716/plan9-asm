//go:build plan9_record

package sortedset

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{{Name: "avx", Need: "avx", Fn: intersect16}}
