//go:build plan9_record

package jsonstring

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: scanStringAVX2},
}
