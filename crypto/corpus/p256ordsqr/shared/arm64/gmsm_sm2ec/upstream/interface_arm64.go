//go:build (amd64 || arm64 || s390x || ppc64le || loong64 || riscv64) && !purego

package sm2ec

// Montgomery square modulo org(G), repeated n times (n >= 1).
//
//go:noescape
func p256OrdSqr(res, in *p256OrdElement, n int)
