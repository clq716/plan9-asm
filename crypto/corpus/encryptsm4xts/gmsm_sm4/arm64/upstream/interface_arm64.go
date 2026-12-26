//go:build (amd64 || arm64) && !purego

package sm4

//go:noescape
func encryptSm4Xts(xk *uint32, tweak *[BlockSize]byte, dst, src []byte, isGB bool)
