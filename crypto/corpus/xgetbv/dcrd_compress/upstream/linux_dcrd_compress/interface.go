// Copyright (c) 2024 The Decred developers
// Use of this source code is governed by an ISC
// license that can be found in the LICENSE file.
//
// Feature detection originally written by Dave Collins Feb 2019.  Additional
// cleanup and comments added Jul 2024.

//go:build !purego

package compress

// xgetbv provides access to the XGETBV opcode to read the contents of the
// extended control register with ECX = 0x00.
//
//go:noescape
func xgetbv() (eax uint32)
