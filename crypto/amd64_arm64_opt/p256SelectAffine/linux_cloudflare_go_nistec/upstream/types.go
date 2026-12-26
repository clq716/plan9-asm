//go:build amd64 || arm64

package nistec

type p256Element [4]uint64
type p256AffinePoint struct{ x, y p256Element }
type p256AffineTable [32]p256AffinePoint
