// Copyright 2012 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build amd64 && gc && !purego

// Vector decoding helpers from internal/poly1305/poly1305_test.go.
package poly1305

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"testing"
)

type test struct {
	in    string
	key   string
	tag   string
	state string
}

func (t *test) Input() []byte {
	in, err := hex.DecodeString(t.in)
	if err != nil {
		panic(err)
	}
	return in
}

func (t *test) Key() [32]byte {
	buf, err := hex.DecodeString(t.key)
	if err != nil {
		panic(err)
	}
	var key [32]byte
	copy(key[:], buf[:32])
	return key
}

func (t *test) Tag() [16]byte {
	buf, err := hex.DecodeString(t.tag)
	if err != nil {
		panic(err)
	}
	var tag [16]byte
	copy(tag[:], buf[:16])
	return tag
}

func (t *test) InitialState() [3]uint64 {
	// state is hex encoded in big-endian byte order
	if t.state == "" {
		return [3]uint64{0, 0, 0}
	}
	buf, err := hex.DecodeString(t.state)
	if err != nil {
		panic(err)
	}
	if len(buf) != 3*8 {
		panic("incorrect state length")
	}
	return [3]uint64{
		binary.BigEndian.Uint64(buf[16:24]),
		binary.BigEndian.Uint64(buf[8:16]),
		binary.BigEndian.Uint64(buf[0:8]),
	}
}

func TestUpdateVectors(t *testing.T) {
	for i, v := range testData {
		raw, key, want := v.Input(), v.Key(), v.Tag()
		for _, off := range []int{0, 1} {
			msg := make([]byte, len(raw)+off)[off:]
			copy(msg, raw)
			var state macState
			initialize(&key, &state)
			state.h = v.InitialState()
			before := state
			update(&state, msg)
			var got [TagSize]byte
			finalize(&got, &state.h, &state.s)
			if got != want || state.r != before.r || state.s != before.s || !bytes.Equal(msg, raw) {
				t.Fatalf("vector %d, offset %d, got %x, want %x", i, off, got, want)
			}
		}
	}
}

func TestUpdateChunks(t *testing.T) {
	key := testData[0].Key()
	buf := make([]byte, 256)
	for i := range buf {
		buf[i] = byte(i*37 + 1)
	}
	for _, n := range []int{0, 1, 15, 16, 17, 31, 32, 33, 47, 48, 49, 95, 128, 255, 256} {
		var got macState
		initialize(&key, &got)
		want := got
		updateGeneric(&want, buf[:n])
		for i := 0; i < n; i += TagSize {
			update(&got, buf[i:min(n, i+TagSize)])
		}
		if n == 0 {
			update(&got, nil)
		}
		var g, w [TagSize]byte
		finalize(&g, &got.h, &got.s)
		finalize(&w, &want.h, &want.s)
		if g != w {
			t.Fatalf("length %d, got %x, want %x", n, g, w)
		}
	}
}

func BenchmarkUpdate(b *testing.B) {
	key := testData[0].Key()
	var state macState
	initialize(&key, &state)
	buf := make([]byte, 1024)
	for i := range buf {
		buf[i] = byte(i*37 + 1)
	}
	b.SetBytes(int64(len(buf)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		update(&state, buf)
	}
}
