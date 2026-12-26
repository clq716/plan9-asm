//go:build amd64 && !purego
// +build amd64,!purego

package fourq

//go:noescape
func fqCmov(c, a *Fq, b int)
