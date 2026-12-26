//go:build linux && go1.25 && !go1.28

package log

//go:noescape
func g0LayoutOK(m uintptr) bool
