//go:build (amd64 || arm64 || ppc64 || ppc64le || loong64 || riscv64) && !purego

package bn256

// Montgomery multiplication. Sets res = in1 * in2 * R⁻¹ mod p.
//
//go:noescape
func gfpMul(c, a, b *gfP)
