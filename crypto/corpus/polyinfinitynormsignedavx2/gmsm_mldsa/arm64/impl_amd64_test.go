//go:build plan9_record

package mldsa

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: polyInfinityNormSignedAVX2},
}
