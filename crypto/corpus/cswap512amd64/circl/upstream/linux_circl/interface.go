//go:build amd64 && !purego
// +build amd64,!purego

package csidh

//go:noescape
func cswap512Amd64(x, y *fp, choice uint8)
