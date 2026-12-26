//go:build arm64

package zstd

func init() {
	c15Exec = sequenceDecs_executeSimple_arm64
}
