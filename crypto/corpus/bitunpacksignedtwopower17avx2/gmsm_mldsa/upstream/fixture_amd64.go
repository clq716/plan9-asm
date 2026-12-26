// Copyright 2025 Sun Yimin. All rights reserved.
// See LICENSE for terms covering these excerpts from github.com/emmansun/gmsm/mldsa.
// Adapted from field.go, mldsa44.go.

//go:build amd64 && !purego

package mldsa

type fieldElement uint32

type ringElement [n]fieldElement

const n = 256 // # of coefficients in the polynomials
