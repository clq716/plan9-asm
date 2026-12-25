package mldsa

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: polyInfinityNormSignedAVX2},
}
