//go:build plan9_record

package bytealg

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx2", Need: "avx2", Fn: broadcastAVX2},
}
