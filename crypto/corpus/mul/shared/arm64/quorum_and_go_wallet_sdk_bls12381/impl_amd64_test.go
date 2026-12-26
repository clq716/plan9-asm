//go:build plan9_record

package bls12381

import (
	"testing"

	"plan9asm/crypto/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "adx", Need: "bmi2 adx", Fn: mulADX},
	{Name: "noadx", Fn: mulNoADX},
}

func portOther(b *testing.B, x, y, z *fe) {}
