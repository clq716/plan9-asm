//go:build plan9_record

package rle

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Need: "bmi2", Fn: encodeBytesBitpackBMI2},
}
