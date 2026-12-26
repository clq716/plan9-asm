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

func updateGeneric(state *[16]uint64, msg []byte) {
	for len(msg) >= 32 {
		m := msg[:32]

		// add message + mul0
		// Interleave operations to hide multiplication
		state[v1+0] += binary.LittleEndian.Uint64(m) + state[mul0+0]
		state[mul0+0] ^= uint64(uint32(state[v1+0])) * (state[v0+0] >> 32)
		state[v0+0] += state[mul1+0]
		state[mul1+0] ^= uint64(uint32(state[v0+0])) * (state[v1+0] >> 32)

		state[v1+1] += binary.LittleEndian.Uint64(m[8:]) + state[mul0+1]
		state[mul0+1] ^= uint64(uint32(state[v1+1])) * (state[v0+1] >> 32)
		state[v0+1] += state[mul1+1]
		state[mul1+1] ^= uint64(uint32(state[v0+1])) * (state[v1+1] >> 32)

		state[v1+2] += binary.LittleEndian.Uint64(m[16:]) + state[mul0+2]
		state[mul0+2] ^= uint64(uint32(state[v1+2])) * (state[v0+2] >> 32)
		state[v0+2] += state[mul1+2]
		state[mul1+2] ^= uint64(uint32(state[v0+2])) * (state[v1+2] >> 32)

		state[v1+3] += binary.LittleEndian.Uint64(m[24:]) + state[mul0+3]
		state[mul0+3] ^= uint64(uint32(state[v1+3])) * (state[v0+3] >> 32)
		state[v0+3] += state[mul1+3]
		state[mul1+3] ^= uint64(uint32(state[v0+3])) * (state[v1+3] >> 32)

		// inlined: zipperMerge(state[v1+0], state[v1+1], &state[v0+0], &state[v0+1])
		{
			val0 := state[v1+0]
			val1 := state[v1+1]
			res := val0 & (0xff << (2 * 8))
			res2 := (val0 & (0xff << (7 * 8))) + (val1 & (0xff << (2 * 8)))
			res += (val1 & (0xff << (7 * 8))) >> 8
			res2 += (val0 & (0xff << (6 * 8))) >> 8
			res += ((val0 & (0xff << (5 * 8))) + (val1 & (0xff << (6 * 8)))) >> 16
			res2 += (val1 & (0xff << (5 * 8))) >> 16
			res += ((val0 & (0xff << (3 * 8))) + (val1 & (0xff << (4 * 8)))) >> 24
			res2 += ((val1 & (0xff << (3 * 8))) + (val0 & (0xff << (4 * 8)))) >> 24
			res += (val0 & (0xff << (1 * 8))) << 32
			res2 += (val1 & 0xff) << 48
			res += val0 << 56
			res2 += (val1 & (0xff << (1 * 8))) << 24

			state[v0+0] += res
			state[v0+1] += res2
		}
		// zipperMerge(state[v1+2], state[v1+3], &state[v0+2], &state[v0+3])
		{
			val0 := state[v1+2]
			val1 := state[v1+3]
			res := val0 & (0xff << (2 * 8))
			res2 := (val0 & (0xff << (7 * 8))) + (val1 & (0xff << (2 * 8)))
			res += (val1 & (0xff << (7 * 8))) >> 8
			res2 += (val0 & (0xff << (6 * 8))) >> 8
			res += ((val0 & (0xff << (5 * 8))) + (val1 & (0xff << (6 * 8)))) >> 16
			res2 += (val1 & (0xff << (5 * 8))) >> 16
			res += ((val0 & (0xff << (3 * 8))) + (val1 & (0xff << (4 * 8)))) >> 24
			res2 += ((val1 & (0xff << (3 * 8))) + (val0 & (0xff << (4 * 8)))) >> 24
			res += (val0 & (0xff << (1 * 8))) << 32
			res2 += (val1 & 0xff) << 48
			res += val0 << 56
			res2 += (val1 & (0xff << (1 * 8))) << 24

			state[v0+2] += res
			state[v0+3] += res2
		}

		// inlined: zipperMerge(state[v0+0], state[v0+1], &state[v1+0], &state[v1+1])
		{
			val0 := state[v0+0]
			val1 := state[v0+1]
			res := val0 & (0xff << (2 * 8))
			res2 := (val0 & (0xff << (7 * 8))) + (val1 & (0xff << (2 * 8)))
			res += (val1 & (0xff << (7 * 8))) >> 8
			res2 += (val0 & (0xff << (6 * 8))) >> 8
			res += ((val0 & (0xff << (5 * 8))) + (val1 & (0xff << (6 * 8)))) >> 16
			res2 += (val1 & (0xff << (5 * 8))) >> 16
			res += ((val0 & (0xff << (3 * 8))) + (val1 & (0xff << (4 * 8)))) >> 24
			res2 += ((val1 & (0xff << (3 * 8))) + (val0 & (0xff << (4 * 8)))) >> 24
			res += (val0 & (0xff << (1 * 8))) << 32
			res2 += (val1 & 0xff) << 48
			res += val0 << 56
			res2 += (val1 & (0xff << (1 * 8))) << 24

			state[v1+0] += res
			state[v1+1] += res2
		}

		//inlined: zipperMerge(state[v0+2], state[v0+3], &state[v1+2], &state[v1+3])
		{
			val0 := state[v0+2]
			val1 := state[v0+3]
			res := val0 & (0xff << (2 * 8))
			res2 := (val0 & (0xff << (7 * 8))) + (val1 & (0xff << (2 * 8)))
			res += (val1 & (0xff << (7 * 8))) >> 8
			res2 += (val0 & (0xff << (6 * 8))) >> 8
			res += ((val0 & (0xff << (5 * 8))) + (val1 & (0xff << (6 * 8)))) >> 16
			res2 += (val1 & (0xff << (5 * 8))) >> 16
			res += ((val0 & (0xff << (3 * 8))) + (val1 & (0xff << (4 * 8)))) >> 24
			res2 += ((val1 & (0xff << (3 * 8))) + (val0 & (0xff << (4 * 8)))) >> 24
			res += (val0 & (0xff << (1 * 8))) << 32
			res2 += (val1 & 0xff) << 48
			res += val0 << 56
			res2 += (val1 & (0xff << (1 * 8))) << 24

			state[v1+2] += res
			state[v1+3] += res2
		}
		msg = msg[32:]
	}
}
