//go:build amd64 && !purego

// Tests for decode64AVX2 (Solana base58 AVX2 kernel).
//
// The kernel takes 64..88 base58 chars and writes a big-endian 64-byte value.
// Return codes: 0 ok, 1 invalid character, 2 value too large. Leading-'1'
// validation is intentionally left to the upstream Go caller and is not part
// of this kernel's contract.
package base58

import (
	"bytes"
	"fmt"
	"math/big"
	"math/rand"
	"testing"
)

var alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"

// refDecode64 is an independent big.Int base58 decoder for the 64-byte
// fixed-width output contract.
func refDecode64(s []byte) (dst [64]byte, code int) {
	x := new(big.Int)
	base := big.NewInt(58)
	inv := [256]int{}
	for i := range inv {
		inv[i] = -1
	}
	for i := 0; i < len(alphabet); i++ {
		inv[alphabet[i]] = i
	}
	for _, c := range s {
		d := inv[c]
		if d < 0 {
			return dst, 1
		}
		x.Mul(x, base)
		x.Add(x, big.NewInt(int64(d)))
	}
	if x.BitLen() > 512 {
		return dst, 2
	}
	b := x.Bytes()
	copy(dst[64-len(b):], b)
	return dst, 0
}

func refEncode64(s []byte) []byte {
	x := new(big.Int).SetBytes(s)
	base := big.NewInt(58)
	mod := new(big.Int)
	var out []byte
	for x.Sign() > 0 {
		x.DivMod(x, base, mod)
		out = append(out, alphabet[mod.Int64()])
	}
	for _, b := range s {
		if b != 0 {
			break
		}
		out = append(out, '1')
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}

func TestTablesInitialized(t *testing.T) {
	// The assembly addresses the qword-widened tables; verify init ran and
	// the widened rows match the source uint32 tables.
	if encTable32q[0][0] != 513735 || encTable64q[0][0] != 2631 || decTable64q[0][0] != 249448 || decTable32q[0][0] != 1277 {
		t.Fatalf("widened tables not initialized: %d %d %d %d", encTable32q[0][0], encTable64q[0][0], decTable64q[0][0], decTable32q[0][0])
	}
	for i := range encTable32 {
		for k := range encTable32[i] {
			if encTable32q[i][k] != uint64(encTable32[i][k]) {
				t.Fatalf("encTable32q[%d][%d] = %d want %d", i, k, encTable32q[i][k], encTable32[i][k])
			}
		}
	}
	for i := range decTable64 {
		for k := range decTable64[i] {
			if decTable64q[i][k] != uint64(decTable64[i][k]) {
				t.Fatalf("decTable64q[%d][%d] = %d want %d", i, k, decTable64q[i][k], decTable64[i][k])
			}
		}
	}
	if base58Chars[0] != '1' || base58Chars[57] != 'z' {
		t.Fatalf("base58Chars corrupted")
	}
}

func checkDecode64(t *testing.T, tag string, in []byte) {
	t.Helper()
	var dst [64]byte
	for i := range dst {
		dst[i] = 0xAA // sentinel: kernel must write all 64 bytes
	}
	orig := append([]byte(nil), in...)
	gotCode := decode64AVX2(&in[0], len(in), &dst)
	wantDst, wantCode := refDecode64(in)
	if !bytes.Equal(in, orig) {
		t.Fatalf("%s: input mutated", tag)
	}
	if gotCode != wantCode {
		t.Fatalf("%s: code = %d, want %d (len=%d in=%q)", tag, gotCode, wantCode, len(in), in)
	}
	if gotCode == 0 && dst != wantDst {
		t.Fatalf("%s: dst mismatch\n got %x\nwant %x", tag, dst, wantDst)
	}
}

func TestDecode64AVX2(t *testing.T) {
	rng := rand.New(rand.NewSource(0x58))
	// Valid fixed-width values: encode random 64-byte values, then test all
	// encoded lengths in the kernel's 64..88 input range.
	lengths := map[int]int{}
	for iter := 0; iter < 300; iter++ {
		var src [64]byte
		rng.Read(src[:])
		// Mix leading zero bytes.
		z := rng.Intn(8)
		for i := 0; i < z; i++ {
			src[i] = 0
		}
		if iter == 0 {
			src = [64]byte{}
		}
		if iter == 1 {
			for i := range src {
				src[i] = 0xFF
			}
		}
		enc := refEncode64(src[:])
		if len(enc) < 64 || len(enc) > 88 {
			t.Fatalf("encoded length %d outside 64..88", len(enc))
		}
		lengths[len(enc)]++
		checkDecode64(t, "valid", enc)
	}
	// Explicitly cover each input length 64..88 with valid values. A 64-byte
	// value can encode to 64..88 chars depending on leading zero bytes ('1's).
	for n := 64; n <= 88; n++ {
		var in []byte
		for tries := 0; ; tries++ {
			in = make([]byte, n)
			for i := range in {
				in[i] = alphabet[rng.Intn(58)]
			}
			if _, c := refDecode64(in); c == 0 {
				break
			}
			if tries > 10000 {
				t.Fatalf("could not build valid %d-char input", n)
			}
		}
		checkDecode64(t, fmt.Sprintf("length-%d", n), in)
	}
	// Boundary: 2^512-1 fits, 2^512 is too large (both 88 digits).
	maxFit := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 512), big.NewInt(1))
	var src [64]byte
	maxFit.FillBytes(src[:])
	encFit := refEncode64(src[:])
	checkDecode64(t, "max-fit", encFit)
	tooBig := new(big.Int).Lsh(big.NewInt(1), 512)
	encTooBig := refEncode64(tooBig.Bytes())
	if len(encTooBig) != 88 {
		t.Fatalf("2^512 encoding length = %d, want 88", len(encTooBig))
	}
	checkDecode64(t, "too-large-2^512", encTooBig)
	// All-'z' 88 chars is far above 2^512.
	allz := bytes.Repeat([]byte{'z'}, 88)
	checkDecode64(t, "too-large-all-z", allz)
	// Invalid characters at several positions (lengths 64 and 88).
	for _, n := range []int{64, 88} {
		baseN := make([]byte, n)
		for i := range baseN {
			baseN[i] = alphabet[(i*7+3)%58]
		}
		// Make sure the input is valid first.
		if _, c := refDecode64(baseN); c != 0 {
			// Use a smaller valid value for n=88.
			val := new(big.Int).Exp(big.NewInt(58), big.NewInt(87), nil)
			var s [64]byte
			val.FillBytes(s[:])
			baseN = refEncode64(s[:])
			if len(baseN) != 88 {
				t.Fatalf("bad 88 setup len=%d", len(baseN))
			}
		}
		checkDecode64(t, "valid-"+string(rune('0'+n/10))+string(rune('0'+n%10)), baseN)
		for _, pos := range []int{0, 1, n / 2, n - 1} {
			for _, bad := range []byte{0, '0', 'O', 'I', 'l', 'z' + 1, 0x80, 0xFF} {
				in := append([]byte(nil), baseN...)
				in[pos] = bad
				var dst [64]byte
				code := decode64AVX2(&in[0], len(in), &dst)
				if code != 1 {
					t.Fatalf("invalid char %#x at %d: code=%d want 1", bad, pos, code)
				}
			}
		}
	}
}

func BenchmarkDecode64AVX2(b *testing.B) {
	var src [64]byte
	for i := range src {
		src[i] = byte(i*13 + 7)
	}
	enc := refEncode64(src[:])
	if len(enc) != 88 {
		// deterministic value with an 88-char encoding
		v := new(big.Int).Exp(big.NewInt(58), big.NewInt(87), nil)
		v.Add(v, big.NewInt(12345))
		var s [64]byte
		v.FillBytes(s[:])
		enc = refEncode64(s[:])
	}
	in := make([]byte, 88)
	copy(in, enc)
	var dst [64]byte
	b.SetBytes(64)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if code := decode64AVX2(&in[0], 88, &dst); code != 0 {
			b.Fatalf("decode64AVX2 returned %d", code)
		}
	}
}
