// Origin: weaviate/weaviate, adapters/repos/db/vector/hnsw/distancer/asm/dot_byte_nibble_arm64.s (BSD-3-Clause).

// Copyright © 2016 - 2026 Weaviate B.V. All rights reserved. BSD-3-Clause,
// see github.com/weaviate/weaviate.

// Package upstream holds the NEON version of weaviate as the baseline for the
// benchmark of the port in the parent directory.
package upstream

//go:noescape
func Dot(q, packed *byte, half int) uint32
