//go:build arm64 && !noasm && gc

package zstd

func init() { c18Dec = sequenceDecs_decode_56_arm64 }
