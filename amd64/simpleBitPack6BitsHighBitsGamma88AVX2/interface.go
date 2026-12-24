// Copyright 2026 Sun Yimin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

//go:build !purego

package mldsa

//go:noescape
func simpleBitPack6BitsHighBitsGamma88AVX2(dst *byte, f *fieldElement)
