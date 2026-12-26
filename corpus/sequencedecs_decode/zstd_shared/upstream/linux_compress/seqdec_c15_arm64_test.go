//go:build arm64

package zstd

func init() {
	c15Dec = sequenceDecs_decode_arm64
}
