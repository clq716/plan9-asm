// Copyright 2026 Cisco Systems, Inc. and its affiliates
// SPDX-License-Identifier: Apache-2.0

//go:build (linux || darwin) && (amd64 || arm64)

package hookpaths

// getg is the address of the calling goroutine's g (goroutine_key_*.s).
func getg() uintptr
