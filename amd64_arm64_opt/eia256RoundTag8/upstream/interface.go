//go:build (amd64 || arm64 || ppc64 || ppc64le || (riscv64 && go1.27)) && !purego

package zuc

//go:noescape
func eia256RoundTag8(t *uint32, keyStream *uint32, p *byte)
