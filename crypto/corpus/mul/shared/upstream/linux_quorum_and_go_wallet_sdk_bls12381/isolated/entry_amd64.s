//go:build amd64

// Isolated entry for mulADX.
//
// The corpus body body/mulADX_amd64.s is copied verbatim as the
// underscore-prefixed _body_mulADX_amd64.s so the go tool ignores it directly.
// The TEXT symbol ·mulADX is package-relative and needs no rebinding. No
// instruction is added, removed or rewritten.
#include "_body_mulADX_amd64.s"
