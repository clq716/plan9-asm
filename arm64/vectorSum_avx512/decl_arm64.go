// Origin: the declaration after Consensys-Incorporated/gnark-crypto, field/koalabear/extensions/ext_amd64.go (Apache-2.0).

// Copyright 2020-2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

package extensions

type E4 [4]uint32

// vectorSumNEON sets res[j] to the sum of a[i][j] over the first N&^1 elements, without
// reduction. For odd N the last element is ignored, as on amd64, where the caller passes
// only even N. The words may be any uint32. res and a must not overlap.
//
//go:noescape
func vectorSumNEON(res *[4]uint64, a *E4, N uint64)
