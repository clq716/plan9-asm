//go:build amd64

package zstd

func init() {
	c15Exec = sequenceDecs_executeSimple_safe_amd64
}
