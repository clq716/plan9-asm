// Copyright 2024 Sun Yimin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

//go:build linux && (amd64 || arm64)

package sm3

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestCopyResultsBy4(t *testing.T) {
	requireCPU(t)
	var m [4][8]uint32
	var ret, expected [128]byte
	for i := 0; i < 4; i++ {
		for j := 0; j < 8; j++ {
			m[i][j] = _K[i*4+j]
		}
	}
	copyResultsBy4(&m[0][0], &ret[0])

	for i := 0; i < 4; i++ {
		for j := 0; j < 8; j++ {
			binary.BigEndian.PutUint32(expected[i*32+j*4:], m[i][j])
		}
	}
	if !bytes.Equal(ret[:], expected[:]) {
		t.Errorf("got %x, expected %x\n", ret[:], expected[:])
	}
}

func BenchmarkCopyResultsBy4(b *testing.B) {
	requireCPU(b)
	var dst [128]byte
	b.SetBytes(128)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		copyResultsBy4(&_K[0], &dst[0])
	}
}
