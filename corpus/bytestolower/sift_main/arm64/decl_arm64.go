package main

// bytesToLower copies length bytes from input to output and replaces A-Z by a-z.
// All other bytes, also those of 0x80 and more, stay unchanged. length must not
// exceed the length of the slices, which are not looked at. output may overlap input
// if it starts at or before it, on amd64 only at the same place or at least 15 bytes
// before. Any other overlap may give wrong results. It needs a CPU with SVE.
//
//go:noescape
func bytesToLower(input []byte, output []byte, length int)
