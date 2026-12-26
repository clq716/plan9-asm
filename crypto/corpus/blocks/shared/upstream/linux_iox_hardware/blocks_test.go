package hardware

import (
	"bytes"
	"encoding/binary"
	"math/bits"
	"os"
	"strings"
	"testing"
)

// ChaCha20 constants and quarterround from RFC 8439; independent reference.
func qr(x *[16]uint32, a, b, c, d int) {
	x[a] += x[b]
	x[d] ^= x[a]
	x[d] = bits.RotateLeft32(x[d], 16)
	x[c] += x[d]
	x[b] ^= x[c]
	x[b] = bits.RotateLeft32(x[b], 12)
	x[a] += x[b]
	x[d] ^= x[a]
	x[d] = bits.RotateLeft32(x[d], 8)
	x[c] += x[d]
	x[b] ^= x[c]
	x[b] = bits.RotateLeft32(x[b], 7)
}

func refChaCha20Blocks(state *[16]uint32, dst, src []byte, nrBlocks int) {
	st := *state
	for n := 0; n < nrBlocks; n++ {
		x := st
		for i := 0; i < 10; i++ {
			qr(&x, 0, 4, 8, 12)
			qr(&x, 1, 5, 9, 13)
			qr(&x, 2, 6, 10, 14)
			qr(&x, 3, 7, 11, 15)
			qr(&x, 0, 5, 10, 15)
			qr(&x, 1, 6, 11, 12)
			qr(&x, 2, 7, 8, 13)
			qr(&x, 3, 4, 9, 14)
		}
		for i := range x {
			x[i] += st[i]
		}
		var ks [64]byte
		for i := 0; i < 16; i++ {
			binary.LittleEndian.PutUint32(ks[i*4:], x[i])
		}
		if src != nil {
			for i := 0; i < 64; i++ {
				dst[n*64+i] = src[n*64+i] ^ ks[i]
			}
		} else {
			copy(dst[n*64:], ks[:])
		}
		ctr := uint64(st[12]) | uint64(st[13])<<32
		ctr++
		st[12] = uint32(ctr)
		st[13] = uint32(ctr >> 32)
	}
	*state = st
}

func makeState() [16]uint32 {
	var st [16]uint32
	st[0], st[1], st[2], st[3] = 0x61707865, 0x3320646e, 0x79622d32, 0x6b206574
	for i := 4; i < 12; i++ {
		st[i] = uint32(0x9e3779b9)*uint32(i) + 0x1234567
	}
	st[12] = 0xdeadbeef
	st[13] = 0x1
	st[14] = 0x01020304
	st[15] = 0xa0b0c0d0
	return st
}

func cpuHasFlag(t *testing.T, flag string) bool {
	t.Helper()
	b, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		t.Fatalf("read /proc/cpuinfo: %v", err)
	}
	for _, line := range strings.Split(string(b), "\n") {
		if !strings.HasPrefix(line, "flags") {
			continue
		}
		for _, f := range strings.Fields(line) {
			if f == flag {
				return true
			}
		}
		return false
	}
	t.Fatalf("no flags line in /proc/cpuinfo")
	return false
}

func checkBlocks(t *testing.T, tag string, fn func(*[16]uint32, []byte, []byte), state [16]uint32, n int, inplace bool) {
	t.Helper()
	const guard = 16
	in := make([]byte, n)
	for i := range in {
		in[i] = byte(i*131 + 17)
	}
	refState := state
	want := make([]byte, n)
	refChaCha20Blocks(&refState, want, in, n/64)

	buf := make([]byte, guard+n+guard)
	for i := range buf {
		buf[i] = 0xa5
	}
	var out, src []byte
	if inplace {
		out = buf[guard : guard+n]
		copy(out, in)
		src = out
	} else {
		out = buf[guard : guard+n]
		src = in
	}
	st := state
	fn(&st, src, out)
	if !bytes.Equal(out, want) {
		t.Fatalf("%s n=%d inplace=%v: output mismatch", tag, n, inplace)
	}
	for i := 0; i < guard; i++ {
		if buf[i] != 0xa5 || buf[guard+n+i] != 0xa5 {
			t.Fatalf("%s n=%d inplace=%v: wrote outside dst slice", tag, n, inplace)
		}
	}
	if st != refState {
		t.Fatalf("%s n=%d inplace=%v: state after = %v, want %v (counter advance only)", tag, n, inplace, st, refState)
	}
	// repeated call advances counter and produces the next blocks
	want2 := make([]byte, n)
	ref2 := refState
	refChaCha20Blocks(&ref2, want2, in, n/64)
	out2 := make([]byte, n)
	fn(&st, in, out2)
	if !bytes.Equal(out2, want2) || st != ref2 {
		t.Fatalf("%s n=%d: second call mismatch", tag, n)
	}
}

func checkNilSrc(t *testing.T, tag string, fn func(*[16]uint32, []byte, []byte), state [16]uint32, n int) {
	t.Helper()
	// Upstream blockWrapper(src==nil) zeroes dst and calls fn(x, dst[:sz], dst[:sz]).
	dst := make([]byte, n)
	refState := state
	want := make([]byte, n)
	refChaCha20Blocks(&refState, want, nil, n/64)
	st := state
	fn(&st, dst, dst)
	if !bytes.Equal(dst, want) {
		t.Fatalf("%s n=%d: keystream mismatch", tag, n)
	}
	if st != refState {
		t.Fatalf("%s n=%d: state mismatch after keystream call", tag, n)
	}
}

func runBlocksSuite(t *testing.T, tag string, fn func(*[16]uint32, []byte, []byte)) {
	t.Helper()
	state := makeState()
	for _, n := range []int{64, 128, 192, 256, 320, 384, 512, 576, 768, 1024, 1152, 4096} {
		checkBlocks(t, tag, fn, state, n, false)
		checkBlocks(t, tag, fn, state, n, true)
		checkNilSrc(t, tag, fn, state, n)
	}
	// counter edge: low word wraps into high word
	st := makeState()
	st[12], st[13] = 0xffffffff, 0x7
	checkBlocks(t, tag, fn, st, 128, false)
}

func TestBlocksAVX2(t *testing.T) {
	if !cpuHasFlag(t, "avx2") {
		t.Fatalf("CPU lacks AVX2; blocksAVX2 requires AVX2")
	}
	runBlocksSuite(t, "blocksAVX2", blocksAVX2)
	// cross-check against SSSE3 implementation
	state := makeState()
	a := make([]byte, 1024)
	b := make([]byte, 1024)
	for i := range a {
		a[i] = byte(i)
	}
	copy(b, a)
	sa, sb := state, state
	blocksAVX2(&sa, a, a)
	blocksSSSE3(&sb, b, b)
	if !bytes.Equal(a, b) || sa != sb {
		t.Fatalf("AVX2 and SSSE3 disagree on 1024-byte in-place input")
	}
}

func TestBlocksSSSE3(t *testing.T) {
	if !cpuHasFlag(t, "ssse3") {
		t.Fatalf("CPU lacks SSSE3; blocksSSSE3 requires SSSE3")
	}
	runBlocksSuite(t, "blocksSSSE3", blocksSSSE3)
	state := makeState()
	a := make([]byte, 512)
	b := make([]byte, 512)
	for i := range a {
		a[i] = byte(3*i + 1)
	}
	copy(b, a)
	sa, sb := state, state
	blocksSSSE3(&sa, a, a)
	blocksAVX2(&sb, b, b)
	if !bytes.Equal(a, b) || sa != sb {
		t.Fatalf("SSSE3 and AVX2 disagree on 512-byte in-place input")
	}
}

var sinkBlocks byte

func benchBlocks(b *testing.B, fn func(*[16]uint32, []byte, []byte)) {
	const n = 4096
	in := make([]byte, n)
	out := make([]byte, n)
	for i := range in {
		in[i] = byte(i*17 + 3)
	}
	st := makeState()
	b.SetBytes(int64(n))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fn(&st, in, out)
	}
	sinkBlocks = out[n-1]
}

func BenchmarkBlocksAVX2(b *testing.B)  { benchBlocks(b, blocksAVX2) }
func BenchmarkBlocksSSSE3(b *testing.B) { benchBlocks(b, blocksSSSE3) }
