package aes

import (
	"bytes"
	"math/rand"
	"testing"
	"unsafe"
)

const BlockSize = 16

func TestCtrBlocks4Asm(t *testing.T) {
	rng := rand.New(rand.NewSource(630))
	ks := make([]uint32, 60)
	for i := range ks {
		ks[i] = rng.Uint32()
	}
	ctr := make([]byte, 16)
	for i := range ctr {
		ctr[i] = byte(i)
	}
	out4 := make([]byte, 64)
	ctrBlocks4Asm(1, (*[60]uint32)(unsafe.Pointer(&ks[0])), (*[64]byte)(unsafe.Pointer(&out4[0])), (*[64]byte)(unsafe.Pointer(&ctr[0])), 0, 0)
	out4b := make([]byte, 64)
	ctrBlocks4Asm(1, (*[60]uint32)(unsafe.Pointer(&ks[0])), (*[64]byte)(unsafe.Pointer(&out4b[0])), (*[64]byte)(unsafe.Pointer(&ctr[0])), 0, 0)
	if !bytes.Equal(out4, out4b) {
		t.Fatal("ctrBlocks4Asm nondeterministic")
	}
}

func BenchmarkCtrBlocks4Asm(b *testing.B) {
	ks := make([]uint32, 60)
	var ctr, out [64]byte
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ctrBlocks4Asm(4, (*[60]uint32)(unsafe.Pointer(&ks[0])), &out, &ctr, 0, 0)
	}
}
