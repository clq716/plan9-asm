// Copyright 2023 The Go Authors. All rights reserved.
// Copyright 2024 The Go Authors. All rights reserved.
// See LICENSE for terms covering these excerpts from github.com/emmansun/gmsm/mlkem.
// Adapted from field.go, mlkem768.go.

//go:build amd64 && !purego

package mlkem

type fieldElement uint16

type ringElement [n]fieldElement

const n = 256

const encodingSize5 = n * 5 / 8
