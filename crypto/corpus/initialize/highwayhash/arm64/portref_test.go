//go:build arm64 || plan9_record

// Origin: minio/highwayhash, highwayhash_generic.go (Apache-2.0).

// Copyright (c) 2017 Minio Inc. All rights reserved.
// Use of this source code is governed by a license that can be
// found in the LICENSE file.

// The generic Go code of github.com/minio/highwayhash (Apache-2.0), used as the
// Go baseline of the benchmarks.

package highwayhash

import "encoding/binary"

const (
	v0   = 0
	v1   = 4
	mul0 = 8
	mul1 = 12
)

var (
	init0 = [4]uint64{0xdbe6d5d5fe4cce2f, 0xa4093822299f31d0, 0x13198a2e03707344, 0x243f6a8885a308d3}
	init1 = [4]uint64{0x3bd39e10cb0ef593, 0xc0acf169b5f18a8c, 0xbe5466cf34e90c6c, 0x452821e638d01377}
)

func initializeGeneric(state *[16]uint64, k []byte) {
	var key [4]uint64

	key[0] = binary.LittleEndian.Uint64(k[0:])
	key[1] = binary.LittleEndian.Uint64(k[8:])
	key[2] = binary.LittleEndian.Uint64(k[16:])
	key[3] = binary.LittleEndian.Uint64(k[24:])

	copy(state[mul0:], init0[:])
	copy(state[mul1:], init1[:])

	for i, k := range key {
		state[v0+i] = init0[i] ^ k
	}

	key[0] = key[0]>>32 | key[0]<<32
	key[1] = key[1]>>32 | key[1]<<32
	key[2] = key[2]>>32 | key[2]<<32
	key[3] = key[3]>>32 | key[3]<<32

	for i, k := range key {
		state[v1+i] = init1[i] ^ k
	}
}
