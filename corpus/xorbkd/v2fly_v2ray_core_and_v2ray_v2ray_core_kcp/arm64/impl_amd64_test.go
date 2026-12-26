//go:build plan9_record

package kcp

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "scalar", Fn: xorbkd},
}
