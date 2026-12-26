// chacha20_amd64.go - AMD64 optimized chacha20.
//
// To the extent possible under law, Yawning Angel has waived all copyright
// and related or neighboring rights to chacha20, using the Creative
// Commons "CC0" public domain dedication. See LICENSE or
// <http://creativecommons.org/publicdomain/zero/1.0/> for full details.

//go:build amd64 && !gccgo && !appengine
// +build amd64,!gccgo,!appengine

package chacha20

func blocksAmd64SSE2(x *uint32, inp, outp *byte, nrBlocks uint)
