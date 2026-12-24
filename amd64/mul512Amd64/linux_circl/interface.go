//go:build amd64 && !purego
// +build amd64,!purego

package csidh

//go:noescape
func mul512Amd64(a, b *fp, c uint64)
