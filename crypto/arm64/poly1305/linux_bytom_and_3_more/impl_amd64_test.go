package poly1305

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: poly1305},
}
