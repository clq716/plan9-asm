//go:build amd64 || arm64

package log

//go:noescape
func needEscapeBlocks(b string) bool
