// Origin: the declaration after Consensys-Incorporated/gnark-crypto, field/babybear/vector_amd64.go (Apache-2.0).

// Copyright 2020-2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

package babybear

type Element [16]uint32

// sumVec16NEON stores the sum of the 16 words of a in t, without reduction. The words
// may be any uint32, not only field elements.
//
//go:noescape
func sumVec16NEON(t *uint64, a *Element)
