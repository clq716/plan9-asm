//go:build amd64 || arm64

package hashtable

import (
	"math/bits"
	"reflect"
	"strings"
	"testing"
	"unsafe"
)

// Upstream hashtable sample table and expected hash states, copied verbatim
// from matrixorigin/matrixone pkg/container/hashtable/hash_test.go
// (commit 9b993d652c7b5c697431445c92e4472c85978a53). Upstream pads slices shorter than StrKeyPadding (16 zero
// bytes) with StrKeyPadding before hashing; that padding is reproduced below.
var data = [][]byte{
	[]byte(""),
	[]byte("a"),
	[]byte("ab"),
	[]byte("abc"),
	[]byte("abcd"),
	[]byte("abcde"),
	[]byte("abcdef"),
	[]byte("abcdefg"),
	[]byte("abcdefgh"),
	[]byte("abcdefghi"),
	[]byte("abcdefghij"),
	[]byte("abcdefghijk"),
	[]byte("abcdefghijkl"),
	[]byte("abcdefghijklm"),
	[]byte("abcdefghijklmn"),
	[]byte("abcdefghijklmno"),
	[]byte("abcdefghijklmnop"),

	[]byte("aaaaaaaaaaaaaaaa"),
	[]byte("aaaaaaaaaaaaaaab"),
	[]byte("aaaaaaaaaaaaaabb"),
	[]byte("aaaaaaaaaaaaabbb"),
	[]byte("aaaaaaaaaaaabbbb"),
	[]byte("aaaaaaaaaaabbbbb"),
	[]byte("aaaaaaaaaabbbbbb"),
	[]byte("aaaaaaaaabbbbbbb"),
	[]byte("aaaaaaaabbbbbbbb"),
	[]byte("aaaaaaabbbbbbbbb"),
	[]byte("aaaaaabbbbbbbbbb"),
	[]byte("aaaaabbbbbbbbbbb"),
	[]byte("aaaabbbbbbbbbbbb"),
	[]byte("aaabbbbbbbbbbbbb"),
	[]byte("aabbbbbbbbbbbbbb"),
	[]byte("abbbbbbbbbbbbbbb"),
	[]byte("bbbbbbbbbbbbbbbb"),

	[]byte("Discard medicine more than two years old."),
	[]byte("He who has a shady past knows that nice guys finish last."),
	[]byte("I wouldn't marry him with a ten foot pole."),
	[]byte("Free! Free!/A trip/to Mars/for 900/empty jars/Burma Shave"),
	[]byte("The days of the digital watch are numbered.  -Tom Stoppard"),
	[]byte("Nepal premier won't resign."),
	[]byte("For every action there is an equal and opposite government program."),
	[]byte("His money is twice tainted: 'taint yours and 'taint mine."),
	[]byte("There is no reason for any individual to have a computer in their home. -Ken Olsen, 1977"),
	[]byte("It's a tiny change to the code and not completely disgusting. - Bob Manchek"),
	[]byte("size:  a.out:  bad magic"),
	[]byte("The major problem is with sendmail.  -Mark Horton"),
	[]byte("Give me a rock, paper and scissors and I will move the world.  CCFestoon"),
	[]byte("If the enemy is within range, then so are you."),
	[]byte("It's well we cannot hear the screams/That we create in others' dreams."),
	[]byte("You remind me of a TV show, but that's all right: I watch it anyway."),
	[]byte("C is as portable as Stonehedge!!"),
	[]byte("Even if I could be Shakespeare, I think I should still choose to be Faraday. - A. Huxley"),
	[]byte("The fugacity of a constituent in a mixture of gases at a given temperature is proportional to its mole fraction.  Lewis-Randall Rule"),
	[]byte("How can you write a big system without C++?  -Paul Glick"),
}

var golden = [][3]uint64{
	{0x57231643ef445469, 0x907b30e073265f45, 0x3dbe062192314be7},
	{0xac9e9519156d61b6, 0x907b30e0cb4e3795, 0x3dbe062192314be7},
	{0xfc172bf910cfb489, 0x907b30e0cb4e3795, 0xa92a358692314be7},
	{0xe380e8838517d5ad, 0x907b30e0cb4e3795, 0xa92a3586b2712bc7},
	{0xd6615c5690de91e7, 0xd3949c4ccb4e3795, 0xa92a3586b2712bc7},
	{0x664c36842476f444, 0x5c18104fcb4e3795, 0xa92a3586b2712bc7},
	{0xbc9df67caa16e686, 0x5c18104f7bfe4c5e, 0xa92a3586b2712bc7},
	{0x5286f5c9d84260e7, 0x5c18104f7bfe4c5e, 0x0d79c222b2712bc7},
	{0xcec5a6d57bc08698, 0x5c18104f7bfe4c5e, 0x0d79c222aa6527cb},
	{0x148024510ca2054d, 0x5c18104f7bfe4c5e, 0x0d79c2226ed092ba},
	{0x95c7ef559e3bf783, 0xb1f5d1637bfe4c5e, 0x0d79c2226ed092ba},
	{0x44cfbb1713178bd8, 0xb1f5d163234ea406, 0x0d79c2226ed092ba},
	{0xb3eb6026586bdac5, 0xb1f5d163234ea406, 0x8c350fef6ed092ba},
	{0xb47e6fe3421b9ad8, 0xb1f5d163234ea406, 0xdbf1cb7c6ed092ba},
	{0x0d58855ff3dd27e5, 0xb1f5d163234ea406, 0xdbf1cb7c07b94001},
	{0x86a874e7541aba8e, 0xb8e7ca6a234ea406, 0xdbf1cb7c07b94001},
	{0x178ce76052430bc8, 0xb8e7ca6a1ee03795, 0xdbf1cb7c07b94001},

	{0x12ad178c4d1ee33b, 0x124ef5b524b71cc7, 0x05243bcb3234f68d},
	{0x9e7bcd3bc92bdfd3, 0x124ef5b502820fd4, 0x05243bcb3234f68d},
	{0x4d703e8106cf3b74, 0x40ea03e702820fd4, 0x05243bcb3234f68d},
	{0x280c1b48b6c5177a, 0x40ea03e702820fd4, 0x05243bcba7a1c729},
	{0xc964aa8f22b4d041, 0x40ea03e702820fd4, 0xa5445b0ba7a1c729},
	{0xdfcd7ebebe26864b, 0x40ea03e702820fd4, 0xbd505707a7a1c729},
	{0x5d853b1cacc46e97, 0x40ea03e7008609d6, 0xbd505707a7a1c729},
	{0x5fad2c4d4bd151b3, 0xf75d7625008609d6, 0xbd505707a7a1c729},
	{0x32b4f455dcbf1a09, 0xf75d7625008609d6, 0xbd50570775ef89b5},
	{0xcbca8bcc5aa76096, 0xf75d7625008609d6, 0xbd5057071236370b},
	{0xf4487c5c7a272dff, 0xf75d7625008609d6, 0xe8faa8521236370b},
	{0x5527e6f273cfdf58, 0xf75d762544c2811a, 0xe8faa8521236370b},
	{0x7b43f98ad98f9496, 0xd7b49fec44c2811a, 0xe8faa8521236370b},
	{0x21653a5986192010, 0x925e304344c2811a, 0xe8faa8521236370b},
	{0x8a2be0cc55ee347e, 0x925e304344c2811a, 0xe8faa85260d2a179},
	{0x980b3114e71025f6, 0x925e304344c2811a, 0xf0e2987a60d2a179},
	{0xa7a33d25621c7562, 0x925e3043f85f1c3b, 0xf0e2987a60d2a179},

	{0xcff785df0b9b7d75, 0xfc0dd3539c80a99b, 0x61df14a1ab58ac9d},
	{0x96edc6e7be627a8f, 0x8df9e77e349fe316, 0xc87a0e284077850b},
	{0x66074051b892e14f, 0xd899939659baad31, 0x94a1828a15d7bb78},
	{0x206fb007ed76faf6, 0x58eecddfc68f169b, 0x33edca360805b586},
	{0xe8a83b6ba5105479, 0x8f33cf4f35c14090, 0x5a8cd440eae9b5f4},
	{0x909a31af7e26a48b, 0x559da96ebc928032, 0xb169282fbbbbf10d},
	{0xa802665115f68538, 0x280d3c804a4abb4f, 0x4aa68bb0f57a03da},
	{0x4a1925e05b4f60dc, 0x28ca4e72b699af7f, 0x6ef7148e66bc3ba0},
	{0xd970d0bd5edfe09d, 0x8975e8361e5c8613, 0x85066606aed75163},
	{0x18fcd7e6d51dfa35, 0xcf4540b6236bc67b, 0x5f28d41c24fd0ff4},
	{0xa4b08260426fd42b, 0xfd4d6f337735decc, 0x7612fdeeb417d78c},
	{0x25c2c14672724512, 0x545ad07a08a1a27f, 0x11ef0ad25b765a6c},
	{0x65590dcfdeb24a70, 0x926c6391b4edc372, 0x5ab9892ff2ec06f9},
	{0xb0b9c6ca8ddbecbd, 0xaffede505f89dcd6, 0x5c7504907eb2ae4b},
	{0x14a86da1e44ac18c, 0xbaffb312e4131a1f, 0xf20a893495216a46},
	{0x797ef5ae825df0fe, 0x23341f9f2abee954, 0x8d5c49cf932b17b8},
	{0x7c02cc3aa4da2f0d, 0x0e257b27eab088d3, 0xd07ca91c7439b4e4},
	{0x48d223630a9b37d5, 0xc37d3048537c6093, 0x902a07e6f97ce01d},
	{0xfd0df89810f88825, 0x85798a1253c0bbbb, 0x52df1e6ecf6d5505},
	{0x66fa326f6a2d8954, 0x98da25cf7a2638f8, 0x7b091be3b213701a},
}


// ---- independent Go model of the AES hash kernel (asm transcription) ----

// CryptedPi<> constants from hash_amd64.s / hash_arm64.s (little-endian DATA qwords).
var cryptedPi = [8][16]byte{
	{0x7c, 0x08, 0x11, 0x3c, 0xb9, 0x33, 0x22, 0x82, 0xda, 0x73, 0xe8, 0xdd, 0x4a, 0x2f, 0xb3, 0xd2},
	{0xdb, 0xbc, 0x17, 0xdd, 0xc7, 0x2f, 0x9c, 0xae, 0xfc, 0x69, 0x15, 0x1a, 0x44, 0x10, 0x91, 0x85},
	{0xc9, 0xb5, 0xff, 0x4f, 0x79, 0x7d, 0x08, 0x47, 0x45, 0x44, 0x41, 0x65, 0xf5, 0xc8, 0xb6, 0xb7},
	{0x8d, 0x8f, 0x30, 0xbb, 0xda, 0x0e, 0x26, 0xfd, 0x13, 0x5a, 0x56, 0xbc, 0x67, 0xfc, 0xde, 0x3d},
	{0x10, 0x4f, 0x54, 0x23, 0x02, 0xd5, 0xc1, 0xe4, 0x2b, 0x19, 0xc3, 0x25, 0x57, 0xe0, 0x40, 0xaf},
	{0xe9, 0x82, 0x63, 0xa1, 0xb9, 0x8a, 0x1d, 0x28, 0xcf, 0xa6, 0x63, 0x3b, 0x90, 0x0c, 0xc1, 0xdd},
	{0x72, 0xdf, 0xe8, 0x03, 0xd6, 0x3a, 0x2d, 0x85, 0xeb, 0x1d, 0x01, 0xd1, 0x57, 0x2b, 0x64, 0xa6},
	{0xb9, 0xb6, 0xb7, 0x1c, 0x5a, 0xd2, 0x63, 0x50, 0x6e, 0xe4, 0xe8, 0x41, 0x62, 0x3e, 0x62, 0xb2},
}

var aesSbox = [256]byte{
	0x63, 0x7c, 0x77, 0x7b, 0xf2, 0x6b, 0x6f, 0xc5, 0x30, 0x01, 0x67, 0x2b, 0xfe, 0xd7, 0xab, 0x76,
	0xca, 0x82, 0xc9, 0x7d, 0xfa, 0x59, 0x47, 0xf0, 0xad, 0xd4, 0xa2, 0xaf, 0x9c, 0xa4, 0x72, 0xc0,
	0xb7, 0xfd, 0x93, 0x26, 0x36, 0x3f, 0xf7, 0xcc, 0x34, 0xa5, 0xe5, 0xf1, 0x71, 0xd8, 0x31, 0x15,
	0x04, 0xc7, 0x23, 0xc3, 0x18, 0x96, 0x05, 0x9a, 0x07, 0x12, 0x80, 0xe2, 0xeb, 0x27, 0xb2, 0x75,
	0x09, 0x83, 0x2c, 0x1a, 0x1b, 0x6e, 0x5a, 0xa0, 0x52, 0x3b, 0xd6, 0xb3, 0x29, 0xe3, 0x2f, 0x84,
	0x53, 0xd1, 0x00, 0xed, 0x20, 0xfc, 0xb1, 0x5b, 0x6a, 0xcb, 0xbe, 0x39, 0x4a, 0x4c, 0x58, 0xcf,
	0xd0, 0xef, 0xaa, 0xfb, 0x43, 0x4d, 0x33, 0x85, 0x45, 0xf9, 0x02, 0x7f, 0x50, 0x3c, 0x9f, 0xa8,
	0x51, 0xa3, 0x40, 0x8f, 0x92, 0x9d, 0x38, 0xf5, 0xbc, 0xb6, 0xda, 0x21, 0x10, 0xff, 0xf3, 0xd2,
	0xcd, 0x0c, 0x13, 0xec, 0x5f, 0x97, 0x44, 0x17, 0xc4, 0xa7, 0x7e, 0x3d, 0x64, 0x5d, 0x19, 0x73,
	0x60, 0x81, 0x4f, 0xdc, 0x22, 0x2a, 0x90, 0x88, 0x46, 0xee, 0xb8, 0x14, 0xde, 0x5e, 0x0b, 0xdb,
	0xe0, 0x32, 0x3a, 0x0a, 0x49, 0x06, 0x24, 0x5c, 0xc2, 0xd3, 0xac, 0x62, 0x91, 0x95, 0xe4, 0x79,
	0xe7, 0xc8, 0x37, 0x6d, 0x8d, 0xd5, 0x4e, 0xa9, 0x6c, 0x56, 0xf4, 0xea, 0x65, 0x7a, 0xae, 0x08,
	0xba, 0x78, 0x25, 0x2e, 0x1c, 0xa6, 0xb4, 0xc6, 0xe8, 0xdd, 0x74, 0x1f, 0x4b, 0xbd, 0x8b, 0x8a,
	0x70, 0x3e, 0xb5, 0x66, 0x48, 0x03, 0xf6, 0x0e, 0x61, 0x35, 0x57, 0xb9, 0x86, 0xc1, 0x1d, 0x9e,
	0xe1, 0xf8, 0x98, 0x11, 0x69, 0xd9, 0x8e, 0x94, 0x9b, 0x1e, 0x87, 0xe9, 0xce, 0x55, 0x28, 0xdf,
	0x8c, 0xa1, 0x89, 0x0d, 0xbf, 0xe6, 0x42, 0x68, 0x41, 0x99, 0x2d, 0x0f, 0xb0, 0x54, 0xbb, 0x16,
}

func xtime(a byte) byte {
	if a&0x80 != 0 {
		return a<<1 ^ 0x1b
	}
	return a << 1
}

// refAesEnc is one AES round: MixColumns(ShiftRows(SubBytes(state))) XOR key.
func refAesEnc(state, key *[16]byte) [16]byte {
	var s, t, o [16]byte
	for i := 0; i < 16; i++ {
		s[i] = aesSbox[state[i]]
	}
	for c := 0; c < 4; c++ {
		for r := 0; r < 4; r++ {
			t[c*4+r] = s[((c+r)%4)*4+r]
		}
	}
	for c := 0; c < 4; c++ {
		a0, a1, a2, a3 := t[4*c], t[4*c+1], t[4*c+2], t[4*c+3]
		o[4*c] = xtime(a0) ^ xtime(a1) ^ a1 ^ a2 ^ a3
		o[4*c+1] = a0 ^ xtime(a1) ^ xtime(a2) ^ a2 ^ a3
		o[4*c+2] = a0 ^ a1 ^ xtime(a2) ^ xtime(a3) ^ a3
		o[4*c+3] = xtime(a0) ^ a0 ^ a1 ^ a2 ^ xtime(a3)
	}
	for i := 0; i < 16; i++ {
		o[i] ^= key[i]
	}
	return o
}

func le64(b []byte) uint64 {
	_ = bits.OnesCount64
	return uint64(b[0]) | uint64(b[1])<<8 | uint64(b[2])<<16 | uint64(b[3])<<24 |
		uint64(b[4])<<32 | uint64(b[5])<<40 | uint64(b[6])<<48 | uint64(b[7])<<56
}

// refAESHash mirrors hash_amd64.s / hash_arm64.s aesBytesBatchGenHashStates for
// one byte slice (16-byte tail reads require len(d) >= 16).
func refAESHash(d []byte) [3]uint64 {
	st := cryptedPi
	n := len(d)
	ax := 0
	dx := n - 0x40
	for ax < dx {
		for _, p := range []struct{ i, off int }{{0, 0}, {4, 0}, {1, 16}, {5, 16}, {2, 32}, {6, 32}, {3, 48}, {7, 48}} {
			var key [16]byte
			copy(key[:], d[ax+p.off:])
			st[p.i] = refAesEnc(&st[p.i], &key)
		}
		ax += 0x40
	}
	dx = n - 0x10
	if ax < dx {
		var key [16]byte
		copy(key[:], d[ax:])
		st[0] = refAesEnc(&st[0], &key)
		st[4] = refAesEnc(&st[4], &key)
		ax += 16
		if ax < dx {
			copy(key[:], d[ax:])
			st[1] = refAesEnc(&st[1], &key)
			st[5] = refAesEnc(&st[5], &key)
			ax += 16
			if ax < dx {
				copy(key[:], d[ax:])
				st[2] = refAesEnc(&st[2], &key)
				st[6] = refAesEnc(&st[6], &key)
			}
		}
	}
	{
		var key [16]byte
		copy(key[:], d[dx:])
		st[3] = refAesEnc(&st[3], &key)
		st[7] = refAesEnc(&st[7], &key)
	}
	st[0] = refAesEnc(&st[0], &st[1])
	st[3] = refAesEnc(&st[3], &st[2])
	st[3] = refAesEnc(&st[3], &st[0])
	st[3] = refAesEnc(&st[3], &st[3])
	st[3] = refAesEnc(&st[3], &st[3])
	st[3] = refAesEnc(&st[3], &st[3])
	st[5] = refAesEnc(&st[5], &st[6])
	st[4] = refAesEnc(&st[4], &st[7])
	st[4] = refAesEnc(&st[4], &st[5])
	var sh [16]byte
	copy(sh[:8], st[3][8:])
	copy(sh[8:], st[3][:8])
	var v [16]byte
	for i := range v {
		v[i] = st[3][i] ^ sh[i]
	}
	var out [3]uint64
	out[0] = le64(v[:8]) ^ uint64(n)
	out[1] = le64(st[4][:8])
	out[2] = le64(st[4][8:])
	return out
}

func paddedInputs() [][]byte {
	inputs := make([][]byte, len(data))
	for i := range data {
		if len(data[i]) < len(StrKeyPadding) {
			b := make([]byte, len(StrKeyPadding))
			copy(b, data[i])
			inputs[i] = b
		} else {
			inputs[i] = append([]byte(nil), data[i]...)
		}
	}
	return inputs
}

func TestAesBytesBatchGenHashStates(t *testing.T) {
	if !cpuHasFlags("avx", "aes") && !cpuHasFlags("aes", "pmull") {
		t.Fatalf("CPU lacks AVX+AES / AES+PMULL; cannot exercise aesBytesBatchGenHashStates")
	}
	fp1 := reflect.ValueOf(BytesBatchGenHashStates).Pointer()
	fp2 := reflect.ValueOf(aesBytesBatchGenHashStates).Pointer()
	if fp1 != fp2 {
		t.Fatalf("dispatch did not select aesBytesBatchGenHashStates (fp1=%#x fp2=%#x)", fp1, fp2)
	}
	inputs := paddedInputs()
	if len(inputs) != len(golden) {
		t.Fatalf("sample table mismatch: %d inputs vs %d golden", len(inputs), len(golden))
	}
	const sentinel0 = uint64(0x1111222233334444)
	const sentinel1 = uint64(0x5555666677778888)
	states := make([][3]uint64, len(inputs)+2)
	states[0] = [3]uint64{sentinel0, sentinel0, sentinel0}
	states[len(inputs)+1] = [3]uint64{sentinel1, sentinel1, sentinel1}
	BytesBatchGenHashStates(&inputs[0], &states[1], len(inputs))
	for i := range inputs {
		if states[i+1] != golden[i] {
			t.Fatalf("dispatch slot %d (%q): got %016x %016x %016x want %016x %016x %016x", i, inputs[i], states[i+1][0], states[i+1][1], states[i+1][2], golden[i][0], golden[i][1], golden[i][2])
		}
	}
	if states[0] != [3]uint64{sentinel0, sentinel0, sentinel0} || states[len(inputs)+1] != [3]uint64{sentinel1, sentinel1, sentinel1} {
		t.Fatalf("batch wrote outside its output slots (sentinels clobbered)")
	}
	direct := make([][3]uint64, len(inputs))
	aesBytesBatchGenHashStates(&inputs[0], &direct[0], len(inputs))
	for i := range inputs {
		if direct[i] != golden[i] {
			t.Fatalf("direct slot %d: got %v want %v", i, direct[i], golden[i])
		}
	}
	for i := range inputs {
		got := refAESHash(inputs[i])
		if got != golden[i] {
			t.Fatalf("Go model slot %d (%q): got %016x %016x %016x want %016x %016x %016x", i, inputs[i], got[0], got[1], got[2], golden[i][0], golden[i][1], golden[i][2])
		}
	}
}

func TestAesBytesBatchBoundaries(t *testing.T) {
	if !cpuHasFlags("avx", "aes") && !cpuHasFlags("aes", "pmull") {
		t.Fatalf("CPU lacks AVX+AES / AES+PMULL")
	}
	lens := []int{16, 17, 31, 32, 33, 47, 48, 49, 63, 64, 65, 79, 80, 81, 95, 96, 97, 111, 112, 113, 127, 128, 129, 159, 160, 191, 192, 193, 255, 256, 257, 511, 512, 513}
	inputs := make([][]byte, len(lens))
	state := uint64(0x0123456789abcdef)
	for i, l := range lens {
		b := make([]byte, l)
		for j := range b {
			state = state*6364136223846793005 + 1442695040888963407
			b[j] = byte(state >> 33)
		}
		inputs[i] = b
	}
	const sent = uint64(0xfeedfacecafebeef)
	states := make([][3]uint64, len(inputs)+2)
	states[0] = [3]uint64{sent, sent, sent}
	states[len(inputs)+1] = [3]uint64{sent, sent, sent}
	aesBytesBatchGenHashStates(&inputs[0], &states[1], len(inputs))
	for i := range inputs {
		want := refAESHash(inputs[i])
		if states[i+1] != want {
			t.Fatalf("len %d batch: got %v want %v", lens[i], states[i+1], want)
		}
		var one [3]uint64
		aesBytesBatchGenHashStates(&inputs[i], &one, 1)
		if one != want {
			t.Fatalf("len %d single: got %v want %v", lens[i], one, want)
		}
	}
	if states[0] != [3]uint64{sent, sent, sent} || states[len(inputs)+1] != [3]uint64{sent, sent, sent} {
		t.Fatalf("sentinels clobbered")
	}
	for _, n := range []int{1, 2, 3, 7, 16, len(inputs)} {
		out := make([][3]uint64, n+2)
		for i := range out {
			out[i] = [3]uint64{sent, sent, sent}
		}
		aesBytesBatchGenHashStates(&inputs[0], &out[1], n)
		for i := 0; i < n; i++ {
			if out[i+1] != refAESHash(inputs[i]) {
				t.Fatalf("prefix n=%d slot %d mismatch", n, i)
			}
		}
		if out[0] != [3]uint64{sent, sent, sent} || out[n+1] != [3]uint64{sent, sent, sent} {
			t.Fatalf("prefix n=%d wrote out of range", n)
		}
	}
	swapped := [][]byte{inputs[1], inputs[0], inputs[2]}
	var out [3][3]uint64
	aesBytesBatchGenHashStates(&swapped[0], &out[0], 3)
	if out[0] != refAESHash(inputs[1]) || out[1] != refAESHash(inputs[0]) || out[2] != refAESHash(inputs[2]) {
		t.Fatalf("slot independence check failed: %v", out)
	}
	if unsafe.Sizeof([1][]byte{}) != 24 {
		t.Fatalf("unexpected slice header size")
	}
}

var sinkState uint64

func BenchmarkAesBytesBatchGenHashStates(b *testing.B) {
	batch := make([][]byte, 8)
	for i := range batch {
		batch[i] = []byte(strings.Repeat("abcdefgh", 8))
	}
	states := make([][3]uint64, len(batch))
	b.SetBytes(int64(len(batch) * 64))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		aesBytesBatchGenHashStates(&batch[0], &states[0], len(batch))
	}
	sinkState = states[0][0]
}
