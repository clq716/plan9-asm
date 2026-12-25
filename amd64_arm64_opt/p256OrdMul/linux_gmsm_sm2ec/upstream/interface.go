//go:build (amd64 || arm64 || s390x || ppc64le || loong64 || riscv64) && !purego

package sm2ec

// Montgomery multiplication modulo org(G). Sets res = in1 * in2 * R⁻¹.
//
//go:noescape
func p256OrdMul(res, in1, in2 *p256OrdElement)
