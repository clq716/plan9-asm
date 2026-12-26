//go:build !purego

package sm3

//go:noescape
func blockSIMD(dig *digest, p []byte)
