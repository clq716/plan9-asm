//go:build amd64

package pixelconv

//go:noescape
func swizzleOpaqueSSSE3(dst, src []byte)
