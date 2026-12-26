// Copyright 2025 Sun Yimin. All rights reserved.
// See LICENSE for terms covering these excerpts from github.com/emmansun/gmsm/mldsa.
// Adapted from field.go.

//go:build amd64 && !purego

package mldsa

type fieldElement uint32

const r = 4193792 // 2³² mod q
