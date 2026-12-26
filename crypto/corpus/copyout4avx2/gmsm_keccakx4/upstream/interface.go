// Copyright 2025 Sun Yimin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

//go:build amd64 && !purego

package keccakx4

//go:noescape
func copyOut4AVX2(state *State4, out0, out1, out2, out3 *byte, lanes int)
