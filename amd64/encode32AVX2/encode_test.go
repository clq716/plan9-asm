//go:build amd64 && !purego

// Tests for encode32AVX2 (Solana base58 AVX2 kernel).
package base58

import (
	"bytes"
	"encoding/hex"
	"math/big"
	"math/rand"
	"testing"
)

var alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"

// refEncode is an independent big.Int base58 encoder (Bitcoin alphabet).
func refEncode(src []byte) []byte {
	x := new(big.Int).SetBytes(src)
	base := big.NewInt(58)
	mod := new(big.Int)
	var out []byte
	for x.Sign() > 0 {
		x.DivMod(x, base, mod)
		out = append(out, alphabet[mod.Int64()])
	}
	for _, b := range src {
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
	if base58Chars[0] != '1' || base58Chars[57] != 'z' {
		t.Fatalf("base58Chars corrupted")
	}
}

func checkEncode32(t *testing.T, tag string, src *[32]byte) {
	t.Helper()
	orig := *src
	var dst [48]byte
	for i := range dst {
		dst[i] = 0xAA // sentinel; kernel must write dst[:n]
	}
	n := encode32AVX2(src, &dst)
	want := refEncode(src[:])
	if *src != orig {
		t.Fatalf("%s: input mutated", tag)
	}
	if n != len(want) {
		t.Fatalf("%s: len = %d, want %d (src=%x)", tag, n, len(want), src[:])
	}
	if n < 0 || n > 48 {
		t.Fatalf("%s: returned length %d out of buffer", tag, n)
	}
	if !bytes.Equal(dst[:n], want) {
		t.Fatalf("%s: got %q, want %q", tag, dst[:n], want)
	}
}

func TestEncode32AVX2(t *testing.T) {
	// Deterministic edge inputs.
	var zero [32]byte
	checkEncode32(t, "zero", &zero)
	var ones [32]byte
	for i := range ones {
		ones[i] = 0xFF
	}
	checkEncode32(t, "all-0xff", &ones)
	for z := 0; z <= 32; z++ {
		var src [32]byte
		for i := z; i < 32; i++ {
			src[i] = byte(0xFF - i)
		}
		checkEncode32(t, "leading-zero-bytes", &src)
	}
	// Upstream ripple slow-path inputs.
	for _, h := range []string{
		"6df6d5331ee396d5c9fefd53ec237a5375defb6fc0bc0e05625812a69bd3ce4e",
		"f61687c75556f5c368d8a755e40d99aafe2073418c32a2b5004fa141fad3d4c4",
	} {
		b, err := hex.DecodeString(h)
		if err != nil {
			t.Fatal(err)
		}
		var src [32]byte
		copy(src[:], b)
		checkEncode32(t, "ripple-"+h[:8], &src)
	}
	// Random inputs including leading zero bytes.
	rng := rand.New(rand.NewSource(71))
	for iter := 0; iter < 300; iter++ {
		var src [32]byte
		rng.Read(src[:])
		if iter%3 == 0 {
			z := rng.Intn(33)
			for i := 0; i < z; i++ {
				src[i] = 0
			}
		}
		checkEncode32(t, "random", &src)
	}
}

func BenchmarkEncode32AVX2(b *testing.B) {
	var src [32]byte
	for i := range src {
		src[i] = byte(i*37 + 11)
	}
	var dst [48]byte
	b.SetBytes(32)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if n := encode32AVX2(&src, &dst); n == 0 {
			b.Fatal("empty output")
		}
	}
}
