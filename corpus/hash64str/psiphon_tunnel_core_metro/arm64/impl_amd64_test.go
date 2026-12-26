//go:build plan9_record

package metro

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: Hash64Str},
}
