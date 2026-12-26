//go:build amd64

package pixelconv

//go:noescape
func swizzleOpaqueAVX2(dst, src []byte)
