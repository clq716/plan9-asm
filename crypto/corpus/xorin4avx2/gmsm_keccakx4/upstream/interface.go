// Copyright 2025 Sun Yimin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

//go:build amd64 && !purego

package keccakx4

//go:noescape
func xorIn4AVX2(state *State4, in0, in1, in2, in3 *byte, lanes int)
