package sm4

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"math/rand"
	"runtime"
	"testing"
)

// ghashMul multiplies in GF(2**128) with the bit order of NIST SP 800-38D.
func ghashMul(x, y [16]byte) (z [16]byte) {
	for i := 0; i < 128; i++ {
		if x[i/8]>>(7-i%8)&1 != 0 {
			for j := range z {
				z[j] ^= y[j]
			}
		}
		carry := y[15] & 1
		for j := 15; j > 0; j-- {
			y[j] = y[j]>>1 | y[j-1]<<7
		}
		y[0] >>= 1
		if carry != 0 {
			y[0] ^= 0xe1
		}
	}
	return z
}

func ghashUpdate(state, h [16]byte, data []byte) [16]byte {
	for len(data) > 0 {
		var block [16]byte
		data = data[copy(block[:], data):]
		for i := range state {
			state[i] ^= block[i]
		}
		state = ghashMul(state, h)
	}
	return state
}

// halves returns the field element as the assembly keeps it in memory.
func halves(high, low uint64) (first, second uint64) {
	if runtime.GOARCH == "arm64" {
		return high, low
	}
	return low, high
}

// referenceTable builds the product table: H**8 down to H**1, each doubled and followed by the xor of its halves.
func referenceTable(h [16]byte) (table [256]byte) {
	power := h
	for i := 7; i >= 0; i-- {
		high, low := binary.BigEndian.Uint64(power[:8]), binary.BigEndian.Uint64(power[8:])
		carry := high >> 63
		high, low = high<<1|low>>63, low<<1
		high, low = high^carry*0xc200000000000000, low^carry
		first, second := halves(high, low)
		for j, v := range []uint64{first, second, high ^ low, high ^ low} {
			binary.LittleEndian.PutUint64(table[i*32+j*8:], v)
		}
		power = ghashMul(power, h)
	}
	return table
}

// referenceGCM applies counter mode, starting at counter+1 like the assembly, and returns the hash state over the ciphertext, starting from state.
func referenceGCM(rk *[32]uint32, h, counter, state [16]byte, in []byte, decrypt bool) ([]byte, [16]byte) {
	out := make([]byte, len(in))
	for i := range in {
		if i%16 == 0 {
			binary.BigEndian.PutUint32(counter[12:], binary.BigEndian.Uint32(counter[12:])+1)
		}
		var stream [16]byte
		encryptBlockGo(rk, stream[:], counter[:])
		out[i] = in[i] ^ stream[i%16]
	}
	if decrypt {
		return out, ghashUpdate(state, h, in)
	}
	return out, ghashUpdate(state, h, out)
}

// TestBoundaryInputs checks output and hash state for every length up to 40 blocks.
func TestBoundaryInputs(t *testing.T) {
	unhex := func(s string) []byte {
		b, err := hex.DecodeString(s)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	var enc, dec [32]uint32
	var h, zero, counter [16]byte

	// RFC 8998, appendix A.1 validates the reference itself.
	expandKeyGo(unhex("0123456789abcdeffedcba9876543210"), &enc, &dec)
	encryptBlockGo(&enc, h[:], zero[:])
	copy(counter[:], unhex("00001234567800000000abcd00000001"))
	aad := unhex("feedfacedeadbeeffeedfacedeadbeefabaddad2")
	plain := unhex("aaaaaaaaaaaaaaaabbbbbbbbbbbbbbbbccccccccccccccccddddddddddddddddeeeeeeeeeeeeeeeeffffffffffffffffeeeeeeeeeeeeeeeeaaaaaaaaaaaaaaaa")
	cipher := unhex("17f399f08c67d5ee19d0dc9969c4bb7d5fd46fd3756489069157b282bb200735d82710ca5c22f0ccfa7cbf93d496ac15a56834cbcf98c397b4024a2691233b8d")
	out, state := referenceGCM(&enc, h, counter, ghashUpdate(zero, h, aad), plain, false)
	var lengths, tag [16]byte
	binary.BigEndian.PutUint64(lengths[:], uint64(len(aad)*8))
	binary.BigEndian.PutUint64(lengths[8:], uint64(len(plain)*8))
	state = ghashUpdate(state, h, lengths[:])
	encryptBlockGo(&enc, tag[:], counter[:])
	for i := range tag {
		tag[i] ^= state[i]
	}
	if !bytes.Equal(out, cipher) || !bytes.Equal(tag[:], unhex("83de3541e4c2b58177e065a9bf7b62ec")) {
		t.Fatalf("the reference fails RFC 8998: ciphertext %x tag %x", out, tag)
	}

	rng := rand.New(rand.NewSource(8998))
	for n := 1; n <= 40*16; n++ {
		key := make([]byte, 16)
		rng.Read(key)
		expandKeyGo(key, &enc, &dec)
		encryptBlockGo(&enc, h[:], zero[:])
		rng.Read(counter[:])
		if n%3 == 0 {
			// The 32-bit block counter wraps inside the message.
			binary.BigEndian.PutUint32(counter[12:], ^uint32(rng.Intn(4)))
		}
		var state [16]byte
		rng.Read(state[:])
		// The assembly may access up to one block past the data, where callers keep the tag.
		src := make([]byte, n+16)
		rng.Read(src)
		dst := bytes.Repeat([]byte{0xa5}, n+48)
		want, wantState := referenceGCM(&enc, h, counter, state, src[:n], false)

		table := referenceTable(h)
		var T [16]byte
		first, second := halves(binary.BigEndian.Uint64(state[:8]), binary.BigEndian.Uint64(state[8:]))
		binary.LittleEndian.PutUint64(T[:8], first)
		binary.LittleEndian.PutUint64(T[8:], second)
		ctr := counter
		gcmSm4Enc(&table, dst[:n], src[:n], &ctr, &T, enc[:])
		high, low := halves(binary.LittleEndian.Uint64(T[:8]), binary.LittleEndian.Uint64(T[8:]))
		var gotState [16]byte
		binary.BigEndian.PutUint64(gotState[:8], high)
		binary.BigEndian.PutUint64(gotState[8:], low)
		if !bytes.Equal(dst[:n], want) {
			t.Fatalf("n=%d: wrong output", n)
		}
		if !bytes.Equal(dst[n+16:], bytes.Repeat([]byte{0xa5}, 32)) {
			t.Fatalf("n=%d: write more than one block past the end", n)
		}
		if gotState != wantState {
			t.Fatalf("n=%d: hash state %x want %x", n, gotState, wantState)
		}
	}
}
