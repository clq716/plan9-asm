// Origin: the declaration after Consensys-Incorporated/gnark-crypto, field/koalabear/extensions/ext_amd64.go (Apache-2.0).

// Copyright 2020-2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

package extensions

type E6 [6]uint32

// vectorSum_E6NEON splits the first N&^7 elements of a into blocks of 48 words and sets
// res[j] to the sum of word j and word j+24 over all blocks, without reduction. So the
// sums stay separated by the position of the element modulo 4: res[6*s+c] belongs to
// coefficient c of the elements a[4*i+s]. Up to seven elements at the end are ignored, as on
// amd64. The words may be any uint32. res and a must not overlap.
//
//go:noescape
func vectorSum_E6NEON(res *[24]uint64, a *E6, N uint64)
