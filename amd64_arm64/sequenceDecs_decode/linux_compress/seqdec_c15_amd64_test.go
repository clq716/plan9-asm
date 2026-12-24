//go:build amd64

package zstd

func init() {
	c15Dec = sequenceDecs_decode_amd64
	c15DecBMI2 = sequenceDecs_decode_bmi2
}
