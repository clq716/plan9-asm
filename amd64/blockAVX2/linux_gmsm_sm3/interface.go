//go:build !purego

package sm3

//go:noescape
func blockAVX2(dig *digest, p []byte)
