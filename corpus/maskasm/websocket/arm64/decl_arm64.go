package websocket

//go:noescape
func maskAsm(b *byte, len int, key uint32) uint32
