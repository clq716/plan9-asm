//go:build plan9_record

package aes

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: CnSingleRoundAsm},
}
