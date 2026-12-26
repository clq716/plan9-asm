//go:build plan9_record

package parquet

import "plan9asm/internal/golden"

// The original declares this in its test file.
type errno int

var impls = []golden.Impl[portFn]{{Name: "amd64", Fn: dictionaryBoundsBE128}}
