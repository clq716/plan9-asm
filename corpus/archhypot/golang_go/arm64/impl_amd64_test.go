//go:build plan9_record

package math

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: archHypot},
}
