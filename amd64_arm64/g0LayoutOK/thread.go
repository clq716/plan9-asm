//go:build linux && (amd64 || arm64) && go1.25 && !go1.28

package log

import _ "unsafe"

//go:linkname runtimeGetm runtime.getm
func runtimeGetm() uintptr
