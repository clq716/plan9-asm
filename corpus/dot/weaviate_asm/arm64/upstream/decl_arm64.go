// Origin: weaviate/weaviate, adapters/repos/db/vector/hnsw/distancer/asm/dot_sve_arm64.s (BSD-3-Clause).

// Copyright (c) 2016 - 2026 Weaviate B.V. All rights reserved.
// BSD-3-Clause, see the LICENSE file of github.com/weaviate/weaviate.

// Package upstream holds the SVE version of weaviate as the baseline for the
// benchmark of the port in the parent directory.
package upstream

//go:noescape
func Dot(a, b, res *float32, len *int)
