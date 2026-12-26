//go:build arm64 || plan9_record

// Origin: golang/go, src/crypto/internal/fips140/edwards25519/field/fe.go (BSD-3-Clause).

// Copyright (c) 2017 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file of the Go distribution.
// reduce from crypto/internal/fips140/edwards25519/field/fe.go of Go 1.26, for the benchmark comparison.

package curve25519

func portReduceGo(v *[5]uint64) {
	const maskLow51Bits = 1<<51 - 1
	l0 := v[0]
	v[0] = v[0]&maskLow51Bits + 19*(v[4]>>51)
	v[4] = v[4]&maskLow51Bits + v[3]>>51
	v[3] = v[3]&maskLow51Bits + v[2]>>51
	v[2] = v[2]&maskLow51Bits + v[1]>>51
	v[1] = v[1]&maskLow51Bits + l0>>51

	c := (v[0] + 19) >> 51
	c = (v[1] + c) >> 51
	c = (v[2] + c) >> 51
	c = (v[3] + c) >> 51
	c = (v[4] + c) >> 51

	v[0] += 19 * c

	v[1] += v[0] >> 51
	v[0] = v[0] & maskLow51Bits
	v[2] += v[1] >> 51
	v[1] = v[1] & maskLow51Bits
	v[3] += v[2] >> 51
	v[2] = v[2] & maskLow51Bits
	v[4] += v[3] >> 51
	v[3] = v[3] & maskLow51Bits
	v[4] = v[4] & maskLow51Bits
}
