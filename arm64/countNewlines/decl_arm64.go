package main

// countNewlines returns the number of newlines among the first length bytes of input.
// 0 <= length <= len(input) must hold; it is not checked. Bytes after length are not
// read. Needs SVE.
//
//go:noescape
func countNewlines(input []byte, length int) int
