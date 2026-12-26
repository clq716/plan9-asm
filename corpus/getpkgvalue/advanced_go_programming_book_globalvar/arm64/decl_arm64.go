package globalvar

// gopkgValue is the variable that GetPkgValue reads.
var gopkgValue = 42

// GetPkgValue returns the current value of gopkgValue with a plain load, which
// gives no ordering with respect to other goroutines.
func GetPkgValue() int
