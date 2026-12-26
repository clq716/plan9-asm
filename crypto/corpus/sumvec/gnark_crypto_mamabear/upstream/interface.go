//go:build !purego

// Copyright 2020-2026 Consensys Incorporated
// Licensed under the Apache License, Version 2.0. See the LICENSE file for details.

package mamabear

//go:noescape
func sumVec(t *uint64, a *Element, n uint64)
