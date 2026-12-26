//go:build plan9_record

package asm

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx512vnni", Need: "avx512f avx512bw avx512_vnni bmi2", Fn: dotByteVNNI512Asm},
}
