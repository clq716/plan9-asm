//go:build amd64

package pixelconv

//go:noescape
func swizzleOpaqueAVX2NT(dst, src []byte)
