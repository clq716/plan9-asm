//go:build plan9_record

package crc64nvme

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "avx512", Need: "avx512f avx512dq vpclmulqdq pclmulqdq sse4_1", Fn: updateAsm512},
}
