// Copyright (c) 2024-2026 The Decred developers
// Use of this source code is governed by an ISC
// license that can be found in the LICENSE file.
//
// Feature detection originally written by Dave Collins Feb 2019 for blake256.
// Additional cleanup and comments added Jul 2024.  Modifications for secp256k1
// made in Jul 2026.

//go:build (386 || amd64) && !purego

package cpufeat

// supportsCPUID returns true when the CPU supports the CPUID opcode.
//
//go:noescape
func supportsCPUID() bool
