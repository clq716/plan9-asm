package base58

import (
	"encoding/hex"
	"testing"
)

// vector constants consumed by the assembly (upstream base58/avx2_amd64.go).
func rep32(b ...byte) (out [32]byte) {
	for i := range out {
		out[i] = b[i%len(b)]
	}
	return
}

var (
	avxIota  = rep32(0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15)
	avxP     = rep32(0, 1, 2, 3, 5, 6, 7, 8, 10, 11, 12, 13, 0x80, 0x80, 0x80, 0x80)
	avxQ     = rep32(4, 0x80, 0x80, 0x80, 9, 0x80, 0x80, 0x80, 14, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80)
	avxW1    = rep32(58, 1)
	avxW2    = rep32(0x24, 0x0D, 1, 0)
	avxLoNib = rep32(20, 31, 31, 31, 31, 31, 31, 31, 31, 29, 30, 10, 2, 10, 10, 8)
	avxHiNib = rep32(0, 0, 0, 1, 2, 4, 8, 16, 0, 0, 0, 0, 0, 0, 0, 0)
	avxB64   = rep32(64)
	avxB73   = rep32(73)
	avxB79   = rep32(79)
	avxB96   = rep32(96)
	avxB108  = rep32(108)
	avxBm6   = rep32(0xFA)
	avxBm7   = rep32(0xF9)
	avxBm49  = rep32(0xCF)
	avxB15   = rep32(0x0F)
	avxD58   = rep32(58, 0, 0, 0)
)

// decTable32q: upstream avx2_amd64.go widens decTable32 (tables.go) into
// qword rows for VPMULUDQ. Values copied verbatim from upstream tables.go.
var decTable32q = [9][8]uint64{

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

// contract from upstream decode.go Decode32: returns 0 on success (dst holds
// the big-endian base58 value), 1 for an invalid character, 2 when the value
// does not fit in 32 bytes.
func TestDecode32AVX2(t *testing.T) {
	vectors := []struct {
		enc string
		hex string
	}{
		{"aXvhkgX93EHzifMF7urqTHq3mxo7Le4G", "000000000000000006578ad9d9b5a50a84be42e0b206540007e1d0ec495ac0c9"},
		{"WmGW1aZehrpEqRv9rH2V29wEKcjaocc6", "000000000000000005a103ec70f34d806f50c6a66343d11c8567584386632b1f"},
		{"G5uyEpDR529MYzRPMdR2kSqAgXmdVRE1", "000000000000000002da573fd1f2b405dd836b1fec8e05dc3a66c4236a30f272"},
		{"LYHzpb6xab86qfTnesL8T4uLiW46YSx2xwcdXTWE", "000001ae6a2078e8a38e55abe96027444c43fabc7fe4a13188a524caf424ae17"},
		{"5bJYzfXsv5zDCz4P25gvoj4cVCt4o92ijspqk3L9fPJ", "012d1bfcc74862eec534a2ed81d420c3f01dd88a7e53ada0f25cced50da334d5"},
		{"6nKsZCTaRJqbMibQaE6bXTJT5mC7rccwFUPdgECc1Hn", "017b2752dcd3a6bdcb17e98739012e07ce30c4c8bd921b17b0208c0b1c9599d5"},
		{"7mSNWFHqHb4sgTBpHDTmN1R7zHabuiyFEVPnWwnWvPa", "01bbbafc5d6fc848b313a02c757b6eb2c94247a3e5557c7ccea7f7304b68ef69"},
		{"8tTLkusBFL38fpEZHBbevuFg7pLKh7qMGcUZwTy5aeA", "02053ebbf08a5c642addf3f863fc9313823ddc0188c303ce884c23ae4f6e76ef"},
	}
	for i, v := range vectors {
		var dst [32]byte
		ret := decode32AVX2(&[]byte(v.enc)[0], len(v.enc), &dst)
		if ret != 0 {
			t.Fatalf("vector %d: ret=%d", i, ret)
		}
		if hex.EncodeToString(dst[:]) != v.hex {
			t.Fatalf("vector %d: dst=%x want %s", i, dst, v.hex)
		}
	}
	// invalid character: 'O' is not in the base58 alphabet
	var dst [32]byte
	s := []byte("O0O0O0O0O0O0O0O0O0O0O0O0O0O0O0O0O0O0O0O0O0O0")
	if ret := decode32AVX2(&s[0], len(s), &dst); ret != 1 {
		t.Fatalf("invalid char: ret=%d", ret)
	}
	// value too large: 44 'z' characters overflow 32 bytes
	z := make([]byte, 44)
	for i := range z {
		z[i] = 'z'
	}
	if ret := decode32AVX2(&z[0], len(z), &dst); ret != 2 {
		t.Fatalf("too large: ret=%d", ret)
	}
}

func BenchmarkDecode32AVX2(b *testing.B) {
	s := []byte("5bJYzfXsv5zDCz4P25gvoj4cVCt4o92ijspqk3L9fPJ")
	var dst [32]byte
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		decode32AVX2(&s[0], len(s), &dst)
	}
}
