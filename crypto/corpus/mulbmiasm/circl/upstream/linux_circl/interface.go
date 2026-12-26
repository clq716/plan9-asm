//go:build amd64 && !purego
// +build amd64,!purego

package csidh

//go:noescape
func mulBmiAsm(res, x, y *fp)
