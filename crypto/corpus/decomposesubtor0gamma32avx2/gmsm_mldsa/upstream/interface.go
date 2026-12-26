// Copyright 2026 Sun Yimin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

//go:build !purego

package mldsa

//go:noescape
func decomposeSubToR0Gamma32AVX2(w, cs2 *fieldElement, out *int32)
