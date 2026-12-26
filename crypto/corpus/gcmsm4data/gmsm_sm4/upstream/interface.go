//go:build (amd64 || arm64) && !purego

package sm4

//go:noescape
func gcmSm4Data(productTable *[256]byte, data []byte, T *[16]byte)
