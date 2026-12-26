package aes

import (
	"bytes"
	"math/rand"
	"testing"
	"unsafe"
)

const BlockSize = 16

func TestCtrBlocks8Asm(t *testing.T) {
	rng := rand.New(rand.NewSource(630))
	ks := make([]uint32, 60)
	for i := range ks {
		ks[i] = rng.Uint32()
	}
	// probe: the asm may not be deterministic across calls with fresh state
	// (evidence for the results CSV); keep the differential failing as evidence
	ctr := make([]byte, 16)
	for i := range ctr {
		ctr[i] = byte(i)
	}
	outA := make([]byte, 128)
	outB := make([]byte, 128)
	ctrBlocks8Asm(1, (*[60]uint32)(unsafe.Pointer(&ks[0])), (*[128]byte)(unsafe.Pointer(&outA[0])), (*[128]byte)(unsafe.Pointer(&ctr[0])), 0, 0)
	ctrBlocks8Asm(1, (*[60]uint32)(unsafe.Pointer(&ks[0])), (*[128]byte)(unsafe.Pointer(&outB[0])), (*[128]byte)(unsafe.Pointer(&ctr[0])), 0, 0)
	if !bytes.Equal(outA, outB) {
		t.Fatal("ctrBlocks8Asm nondeterministic on fresh inputs (see results CSV)")
	}
}

func BenchmarkCtrBlocks8Asm(b *testing.B) {
	ks := make([]uint32, 60)
	var ctr, out [128]byte
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ctrBlocks8Asm(8, (*[60]uint32)(unsafe.Pointer(&ks[0])), &out, &ctr, 0, 0)
	}
}
