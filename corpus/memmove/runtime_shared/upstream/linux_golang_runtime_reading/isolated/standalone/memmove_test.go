package rtmemmove

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"
	"unsafe"
)

// hostCPUFlags reads the Linux-visible CPU features used by the amd64 body.
// AVX is only enabled when the host actually supports it; support_erms only
// selects between two otherwise valid copy sequences and is always safe to
// toggle, but benchmarks use the host value.
func hostCPUFlags() (avx, erms bool) {
	b, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return false, false
	}
	for _, line := range strings.Split(string(b), "\n") {
		if !strings.HasPrefix(line, "flags") && !strings.HasPrefix(line, "Features") {
			continue
		}
		has := map[string]bool{}
		for _, f := range strings.Fields(line) {
			has[f] = true
		}
		return has["avx"], has["erms"]
	}
	return false, false
}

type featureCombo struct{ avx, erms byte }

func featureCombos() []featureCombo {
	avx, _ := hostCPUFlags()
	out := []featureCombo{{0, 0}, {0, 1}}
	if avx {
		out = append(out, featureCombo{1, 0}, featureCombo{1, 1})
	}
	return out
}

func TestMemmove(t *testing.T) {
	oldAVX, oldERMS := useAVXmemmove, support_erms
	defer func() {
		useAVXmemmove, support_erms = oldAVX, oldERMS
	}()
	for _, c := range featureCombos() {
		c := c
		t.Run(fmt.Sprintf("avx=%d_erms=%d", c.avx, c.erms), func(t *testing.T) {
			useAVXmemmove, support_erms = c.avx, c.erms
			testNonOverlapLengths(t)
			testOverlap(t)
		})
	}
}

// testNonOverlapLengths checks every length 0..8192 with rotating unaligned
// source/destination offsets against the stdlib copy oracle, including guard
// bytes around the destination.
func testNonOverlapLengths(t *testing.T) {
	const maxN = 8192
	src := make([]byte, maxN+64)
	dst := make([]byte, maxN+64)
	want := make([]byte, maxN)
	for n := 0; n <= maxN; n++ {
		srcOff := n % 32
		dstOff := (n*7 + 3) % 32
		for i := 0; i < n; i++ {
			src[srcOff+i] = byte((i*131 + n*17 + 7) & 0xff)
		}
		copy(want[:n], src[srcOff:srcOff+n])
		for i := 0; i < dstOff+n+16 && i < len(dst); i++ {
			dst[i] = 0xa5
		}
		memmove(unsafe.Pointer(&dst[dstOff]), unsafe.Pointer(&src[srcOff]), uintptr(n))
		if !bytes.Equal(dst[dstOff:dstOff+n], want[:n]) {
			t.Fatalf("n=%d srcOff=%d dstOff=%d: content mismatch", n, srcOff, dstOff)
		}
		for i := 0; i < dstOff && i < 16; i++ {
			if dst[dstOff-1-i] != 0xa5 {
				t.Fatalf("n=%d dstOff=%d: guard before destination overwritten at -%d", n, dstOff, i+1)
			}
		}
		for i := 0; i < 16 && dstOff+n+i < len(dst); i++ {
			if dst[dstOff+n+i] != 0xa5 {
				t.Fatalf("n=%d dstOff=%d: guard after destination overwritten at +%d", n, dstOff, i)
			}
		}
	}
}

func checkOverlap(t *testing.T, n, srcOff, dstOff int) {
	size := n + srcOff + dstOff + 32
	if size < 64 {
		size = 64
	}
	base := make([]byte, size)
	for i := range base {
		base[i] = byte((i*73 + n*11 + srcOff*5 + dstOff*3 + 1) & 0xff)
	}
	want := append([]byte(nil), base...)
	copy(want[dstOff:dstOff+n], want[srcOff:srcOff+n])
	got := append([]byte(nil), base...)
	memmove(unsafe.Pointer(&got[dstOff]), unsafe.Pointer(&got[srcOff]), uintptr(n))
	if !bytes.Equal(got, want) {
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("n=%d srcOff=%d dstOff=%d: first diff at byte %d: got %#x want %#x", n, srcOff, dstOff, i, got[i], want[i])
			}
		}
	}
}

// testOverlap checks forward overlap (dst > src), backward overlap (dst < src)
// and identical src/dst against the stdlib copy oracle over boundary lengths
// and a deterministic pseudo-random length sample.
func testOverlap(t *testing.T) {
	ns := []int{0, 1, 2, 3, 4, 5, 7, 8, 9, 15, 16, 17, 31, 32, 33, 63, 64, 65, 127, 128, 129, 255, 256, 257, 511, 512, 513, 1023, 1024, 1025, 2047, 2048, 2049, 4095, 4096, 4097, 8191, 8192}
	x := uint32(0x12345678)
	for i := 0; i < 48; i++ {
		x = x*1664525 + 1013904223
		ns = append(ns, int(x%8193))
	}
	deltas := []int{1, 2, 3, 4, 7, 8, 9, 15, 16, 17, 31, 32, 33, 63, 64, 127, 128, 257, 1024}
	for _, n := range ns {
		for _, d := range deltas {
			if d > n {
				continue
			}
			checkOverlap(t, n, 0, d) // forward overlap: dst = src + d
			checkOverlap(t, n, d, 0) // backward overlap: dst = src - d
		}
		checkOverlap(t, n, 0, 0) // identical src and dst
	}
}

func setHostFlags() {
	avx, erms := hostCPUFlags()
	if avx {
		useAVXmemmove = 1
	} else {
		useAVXmemmove = 0
	}
	if erms {
		support_erms = 1
	} else {
		support_erms = 0
	}
}

func benchMemmove(b *testing.B, n int) {
	setHostFlags()
	src := make([]byte, n)
	dst := make([]byte, n)
	for i := range src {
		src[i] = byte(i*37 + 11)
	}
	b.SetBytes(int64(n))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		memmove(unsafe.Pointer(&dst[0]), unsafe.Pointer(&src[0]), uintptr(n))
	}
	b.StopTimer()
	if !bytes.Equal(dst, src) {
		b.Fatalf("benchmark memmove n=%d content mismatch", n)
	}
}

func BenchmarkMemmove64(b *testing.B)   { benchMemmove(b, 64) }
func BenchmarkMemmove4096(b *testing.B) { benchMemmove(b, 4096) }
