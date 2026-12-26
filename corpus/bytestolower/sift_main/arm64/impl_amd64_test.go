//go:build plan9_record

package main

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: bytesToLower},
}
