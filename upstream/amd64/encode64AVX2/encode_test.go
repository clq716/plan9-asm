//go:build amd64 && !purego

// Tests for encode64AVX2 (Solana base58 AVX2 kernel).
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
	for i := range encTable64 {
		for k := range encTable64[i] {
			if encTable64q[i][k] != uint64(encTable64[i][k]) {
				t.Fatalf("encTable64q[%d][%d] = %d want %d", i, k, encTable64q[i][k], encTable64[i][k])
			}
		}
	}
	if base58Chars[0] != '1' || base58Chars[57] != 'z' {
		t.Fatalf("base58Chars corrupted")
	}
}

func checkEncode64(t *testing.T, tag string, src *[64]byte) {
	t.Helper()
	orig := *src
	var dst [96]byte
	for i := range dst {
		dst[i] = 0xAA
	}
	n := encode64AVX2(src, &dst)
	want := refEncode(src[:])
	if *src != orig {
		t.Fatalf("%s: input mutated", tag)
	}
	if n != len(want) {
		t.Fatalf("%s: len = %d, want %d (src=%x)", tag, n, len(want), src[:])
	}
	if n < 0 || n > 96 {
		t.Fatalf("%s: returned length %d out of buffer", tag, n)
	}
	if !bytes.Equal(dst[:n], want) {
		t.Fatalf("%s: got %q, want %q", tag, dst[:n], want)
	}
}

func TestEncode64AVX2(t *testing.T) {
	var zero [64]byte
	checkEncode64(t, "zero", &zero)
	var ones [64]byte
	for i := range ones {
		ones[i] = 0xFF
	}
	checkEncode64(t, "all-0xff", &ones)
	for z := 0; z <= 64; z++ {
		var src [64]byte
		for i := z; i < 64; i++ {
			src[i] = byte(0xFF - i)
		}
		checkEncode64(t, "leading-zero-bytes", &src)
	}
	// Upstream ripple slow-path inputs.
	for _, h := range []string{
		"f69e3013e2ea5dee375824057fbc5c07e7859a4521d47bd1f200e89b0ef6c893db202e8127300dd220ee8e752edf0d19042d30f945221125db6e31a5e542fcea",
		"4fa18e9148ba81e73dbb56a9664595f78f02d456e387b78a5e6d828027e96f76c81b2022c9a2411b664a0aa510510da4cdc5bb2f3ce73a8d058fbb8c0c359762",
		"3daf83075065e87b6278aef6a3364095701a2a00b14885b7f2cc819cfe381cc6741b1f7cf74487293b3d707831c150578847965f0b69a805f0908f0d51745487",
	} {
		b, err := hex.DecodeString(h)
		if err != nil {
			t.Fatal(err)
		}
		var src [64]byte
		copy(src[:], b)
		checkEncode64(t, "ripple-"+h[:8], &src)
	}
	rng := rand.New(rand.NewSource(72))
	for iter := 0; iter < 300; iter++ {
		var src [64]byte
		rng.Read(src[:])
		if iter%3 == 0 {
			z := rng.Intn(65)
			for i := 0; i < z; i++ {
				src[i] = 0
			}
		}
		checkEncode64(t, "random", &src)
	}
}

func BenchmarkEncode64AVX2(b *testing.B) {
	var src [64]byte
	for i := range src {
		src[i] = byte(i*29 + 5)
	}
	var dst [96]byte
	b.SetBytes(64)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if n := encode64AVX2(&src, &dst); n == 0 {
			b.Fatal("empty output")
		}
	}
}
