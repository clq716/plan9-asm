//go:build amd64

// Isolated entry for mulNoADX.
//
// The corpus body body/mulNoADX_amd64.s is copied verbatim as the
// underscore-prefixed _body_mulNoADX_amd64.s so the go tool ignores it directly.
// The TEXT symbol ·mulNoADX is package-relative and needs no rebinding. No
// instruction is added, removed or rewritten.
#include "_body_mulNoADX_amd64.s"
