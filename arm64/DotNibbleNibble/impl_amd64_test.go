package asm

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx2", Need: "avx2", Fn: dotNibbleNibbleAVX2Asm},
	{Name: "avx512vnni", Need: "avx512f avx512bw avx512_vnni bmi2", Fn: dotNibbleNibbleVNNI512Asm},
}
