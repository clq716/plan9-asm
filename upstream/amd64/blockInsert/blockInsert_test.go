package bloom

// Helpers for the assembly under test. The asm references the package
// symbol hasAVX2 (bool gate; upstream this is golang.org/x/sys/cpu X86.HasAVX2)
// and the Block layout from upstream bloom/block.go (type Block [8]Word).

import (
	"os"
	"strings"
	"testing"
)

type Word uint32

type Block [8]Word

func detectAVX2() bool {
	b, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "flags") {
			return strings.Contains(" "+line+" ", " avx2 ")
		}
	}
	return false
}

var hasAVX2 = detectAVX2()

var saltConsts = [8]uint32{0x47b6137b, 0x44974d91, 0x8824ad5b, 0xa2b7289d, 0x705495c7, 0x2df1424b, 0x9efc4947, 0x5c6bfb31}

// refMask is the pure-Go mask function from upstream bloom/block_default.go:
// block[i] = 1 << ((x * salt[i]) >> 27).
func refMask(x uint32) Block {
	var b Block
	for i := uint(0); i < 8; i++ {
		y := x * saltConsts[i]
		b[i] = Word(uint32(1) << (y >> 27))
	}
	return b
}

func newAlignedBlock() *Block { return new(Block) }


func TestBlockInsert(t *testing.T) {
	useAVX2 := []bool{hasAVX2, false}
	names := []string{"native-branch", "fallback-branch"}
	for bi, avx2 := range useAVX2 {
		if avx2 && !detectAVX2() {
			continue
		}
		saved := hasAVX2
		hasAVX2 = avx2
		b := newAlignedBlock()
		var want Block
		for _, x := range []uint32{0, 1, 42, 123456789, 0xffffffff} {
			blockInsert(b, x)
			m := refMask(x)
			for i := range m {
				want[i] |= m[i]
			}
		}
		for i := range want {
			if uint32(b[i]) != uint32(want[i]) {
				t.Fatalf("%s: word[%d] = %#x, want %#x", names[bi], i, uint32(b[i]), uint32(want[i]))
			}
		}
		hasAVX2 = saved
	}
}

func BenchmarkBlockInsert(b *testing.B) {
	blk := newAlignedBlock()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		blockInsert(blk, uint32(i))
	}
}
