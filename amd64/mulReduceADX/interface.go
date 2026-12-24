// Copyright (c) 2026 The Decred developers
// Use of this source code is governed by an ISC
// license that can be found in the LICENSE file.

//go:build !purego

package field4x64

//go:noescape
func mulReduceADX(r *[4]uint64, a, b *[4]uint64)
