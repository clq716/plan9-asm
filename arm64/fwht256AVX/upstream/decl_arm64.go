// Origin: weaviate/weaviate, entities/vectorindex/compression/fast_rotation_arm64.s (BSD-3-Clause).

//                           _       _
// __      _____  __ ___   ___  __ _| |_ ___
// \ \ /\ / / _ \/ _` \ \ / / |/ _` | __/ _ \
//  \ V  V /  __/ (_| |\ V /| | (_| | ||  __/
//   \_/\_/ \___|\__,_| \_/ |_|\__,_|\__\___|
//
//  Copyright © 2016 - 2026 Weaviate B.V. All rights reserved.
//
//  CONTACT: hello@weaviate.io
//

// Package upstream holds the arm64 version of the weaviate project for comparison.
package upstream

//go:noescape
func fwht256NEON(x *float32)

// FWHT is entities/vectorindex/compression.fwht256NEON.
func FWHT(x *float32) { fwht256NEON(x) }
