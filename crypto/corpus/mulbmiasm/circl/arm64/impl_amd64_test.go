//go:build plan9_record

package csidh

import "plan9asm/crypto/internal/golden"

// Declared in the original's test files.

type fp [8]uint64

var p = fp{
	0x1B81B90533C6C87B, 0xC2721BF457ACA835,
	0x516730CC1F0B4F25, 0xA7AAC6C567F35507,
	0x5AFBFCC69322C9CD, 0xB42D083AEDC88C42,
	0xFC8AB0D15E3E4C4A, 0x65B48E8F740F89BF,
}

var pNegInv = fp{0x66c1301f632e294d}

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Need: "bmi2 adx", Fn: mulBmiAsm},
}
