package zuc

//go:noescape
func eia256RoundTag8(t *uint32, keyStream *uint32, p *byte)
