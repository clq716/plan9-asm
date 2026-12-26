// Origin: the declaration after Consensys-Incorporated/gnark-crypto, field/mamabear/vector_amd64.go (Apache-2.0).

// Copyright 2020-2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

package mamabear

type Element [1]uint64

// sumVec adds word j of each of the n blocks of eight words at a to t[j], j = 0..7,
// wrapping around at 2^64. t is accumulated, not overwritten; n may be 0, then a is not
// read. t and a must not overlap.
//
//go:noescape
func sumVec(t *uint64, a *Element, n uint64)
