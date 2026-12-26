//go:build linux && (amd64 || arm64) && go1.25 && !go1.28

package log

// g0LayoutOK reports whether the g/m field offsets hardcoded in the
// architecture specific assembly still match this toolchain: it walks
// g.m -> m.curg -> m.g0 and checks that the saved SP of g0 lies inside the
// stack of g0. m must be the value returned by runtimeGetm, and any wrong m is
// rejected without dereferencing it. Implemented per architecture.
//
// m.gsignal, which vdsoCallG0 also reads, is deliberately not checked: on a
// mismatched layout that slot can hold a non-pointer, and dereferencing it to
// tell the two apart would fault during package init instead of disabling the
// fast path.
//
//go:noescape
func g0LayoutOK(m uintptr) bool
