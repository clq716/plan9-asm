//go:build plan9_record

package compress_sse41

import "plan9asm/crypto/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: Compress},
}
