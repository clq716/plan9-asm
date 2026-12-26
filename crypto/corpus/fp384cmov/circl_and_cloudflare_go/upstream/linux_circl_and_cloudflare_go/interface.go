//go:build (!purego && arm64) || (!purego && amd64)
// +build !purego,arm64 !purego,amd64

package p384

//go:noescape
func fp384Cmov(x, y *fp384, b int)
