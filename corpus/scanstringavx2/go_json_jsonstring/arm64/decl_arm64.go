package jsonstring

import "unsafe"

type nibbleTables struct{ Lo, Hi [16]byte }

// scanStringSVE returns 1 if tables.Lo[b&15] & tables.Hi[b>>4] is not zero for
// some byte b of the n bytes at p, else 0. It reads only these bytes and accepts
// every n >= 0; the amd64 original needs n >= 32. It needs a CPU with SVE.
//
//go:noescape
func scanStringSVE(p unsafe.Pointer, n int, tables *nibbleTables) int
