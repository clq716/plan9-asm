//go:build !arm64

package golden

func scrub() {}

func clockGHz() float64 { return 0 }
