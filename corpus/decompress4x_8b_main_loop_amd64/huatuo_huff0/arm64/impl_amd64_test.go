//go:build plan9_record

package huff0

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: decompress4x_8b_main_loop_amd64},
}
