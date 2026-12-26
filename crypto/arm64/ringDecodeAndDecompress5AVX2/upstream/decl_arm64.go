// Origin: emmansun/gmsm, mlkem/field_arm64.go (MIT).

// Copyright 2026 Sun Yimin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

// Package upstream holds the NEON version of gmsm as the baseline for the
// benchmark of the port in the parent directory.
package upstream

//go:noescape
func RingDecodeAndDecompress5NEON(b *[160]byte, f *[256]uint16)
