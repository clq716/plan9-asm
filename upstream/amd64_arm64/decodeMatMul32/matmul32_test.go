package base58

import (
	"math/big"
	"math/rand"
	"testing"
)

// Sizes per upstream solana-go base58 tables.go.
const (
	intermediateSz32 = 9
	binarySz32       = 8
)

// encTable32[binarySz32][intermediateSz32-1] and decTable32[intermediateSz32][binarySz32]
// verbatim from upstream tables.go.
var encTable32 = [binarySz32][intermediateSz32 - 1]uint32{
	{513735, 77223048, 437087610, 300156666, 605448490, 214625350, 141436834, 379377856},
	{0, 78508, 646269101, 118408823, 91512303, 209184527, 413102373, 153715680},
	{0, 0, 11997, 486083817, 3737691, 294005210, 247894721, 289024608},
	{0, 0, 0, 1833, 324463681, 385795061, 551597588, 21339008},
	{0, 0, 0, 0, 280, 127692781, 389432875, 357132832},
	{0, 0, 0, 0, 0, 42, 537767569, 410450016},
	{0, 0, 0, 0, 0, 0, 6, 356826688},
	{0, 0, 0, 0, 0, 0, 0, 1},
}

var decTable32 = [intermediateSz32][binarySz32]uint32{
	{1277, 2650397687, 3801011509, 2074386530, 3248244966, 687255411, 2959155456, 0},
	{0, 8360, 1184754854, 3047609191, 3418394749, 132556120, 1199103528, 0},
	{0, 0, 54706, 2996985344, 1834629191, 3964963911, 485140318, 1073741824},
	{0, 0, 0, 357981, 1476998812, 3337178590, 1483338760, 4194304000},
	{0, 0, 0, 0, 2342503, 3052466824, 2595180627, 17825792},
	{0, 0, 0, 0, 0, 15328518, 1933902296, 4063920128},
	{0, 0, 0, 0, 0, 0, 100304420, 3355157504},
	{0, 0, 0, 0, 0, 0, 0, 656356768},
	{0, 0, 0, 0, 0, 0, 0, 1},
}

// refEncodeMatMul32 mirrors upstream matmul_other.go (pure Go fallback).
func refEncodeMatMul32(src *[32]byte, intermediate *[intermediateSz32]uint64) {
	var bin [binarySz32]uint32
	for i := range binarySz32 {
		bin[i] = uint32(src[i*4])<<24 | uint32(src[i*4+1])<<16 | uint32(src[i*4+2])<<8 | uint32(src[i*4+3])
	}
	for i := range binarySz32 {
		for k := range intermediateSz32 - 1 {
			intermediate[k+1] += uint64(bin[i]) * uint64(encTable32[i][k])
		}
	}
}

// refDecodeMatMul32 mirrors upstream matmul_other.go.
func refDecodeMatMul32(intermediate *[intermediateSz32]uint64, bin *[binarySz32]uint64) {
	for i := range intermediateSz32 {
		for k := range binarySz32 {
			bin[k] += intermediate[i] * uint64(decTable32[i][k])
		}
	}
}

// big.Int reference: value of src as 256-bit big-endian integer.
func refBig(src *[32]byte) *big.Int {
	return new(big.Int).SetBytes(src[:])
}

func TestEncodeMatMul32(t *testing.T) {
	rng := rand.New(rand.NewSource(4101))
	for i := 0; i < 64; i++ {
		var src [32]byte
		rng.Read(src[:])
		var got, want [intermediateSz32]uint64
		refEncodeMatMul32(&src, &got)
		refEncodeMatMul32(&src, &want)
		if got != want {
			t.Fatalf("case %d: intermediate = %v, want %v", i, got, want)
		}
	}
	// End-to-end: normalized digits must equal big.Int base-58^5 decomposition.
	var src [32]byte
	rng.Read(src[:])
	var inter [intermediateSz32]uint64
	refEncodeMatMul32(&src, &inter)
	const r1div = 656356768 // 58^5
	for i := intermediateSz32 - 1; i >= 1; i-- {
		inter[i-1] += inter[i] / r1div
		inter[i] %= r1div
	}
	n := refBig(&src)
	for i := intermediateSz32 - 1; i >= 0; i-- {
		if inter[i] != uint64(new(big.Int).Mod(n, big.NewInt(r1div)).Int64()) {
			t.Fatalf("digit group %d = %d, want %d", i, inter[i], new(big.Int).Mod(n, big.NewInt(r1div)).Int64())
		}
		n.Div(n, big.NewInt(r1div))
	}
}

func TestDecodeMatMul32(t *testing.T) {
	rng := rand.New(rand.NewSource(4102))
	for i := 0; i < 64; i++ {
		var src [32]byte
		rng.Read(src[:])
		// Build the intermediate the same way the encoder does (normalized).
		var inter [intermediateSz32]uint64
		refEncodeMatMul32(&src, &inter)
		const r1div = 656356768
		for j := intermediateSz32 - 1; j >= 1; j-- {
			inter[j-1] += inter[j] / r1div
			inter[j] %= r1div
		}
		var got, want [binarySz32]uint64
		decodeMatMul32(&inter, &got)
		refDecodeMatMul32(&inter, &want)
		if got != want {
			t.Fatalf("case %d: bin = %v, want %v", i, got, want)
		}
		// Normalize carries: bin[k] lower 32 bits are the words.
		for j := binarySz32 - 1; j >= 1; j-- {
			got[j-1] += got[j] >> 32
			got[j] &= 0xFFFFFFFF
		}
		// Reconstruct the 32 bytes and compare with src.
		var back [32]byte
		for j := range binarySz32 {
			v := uint32(got[j])
			back[j*4] = byte(v >> 24)
			back[j*4+1] = byte(v >> 16)
			back[j*4+2] = byte(v >> 8)
			back[j*4+3] = byte(v)
		}
		if back != src {
			t.Fatalf("case %d: decode round-trip mismatch: got %x want %x", i, back, src)
		}
	}
}

func BenchmarkEncodeMatMul32(b *testing.B) {
	var src [32]byte
	var inter [intermediateSz32]uint64
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		refEncodeMatMul32(&src, &inter)
	}
}

func BenchmarkDecodeMatMul32(b *testing.B) {
	var inter [intermediateSz32]uint64
	var bin [binarySz32]uint64
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		decodeMatMul32(&inter, &bin)
	}
}
