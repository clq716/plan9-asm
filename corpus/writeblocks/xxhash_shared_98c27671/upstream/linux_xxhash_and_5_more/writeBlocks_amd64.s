//go:build !appengine && gc && !purego
// +build !appengine
// +build gc
// +build !purego

// Shared AMD64 assembly. Build constraints belong to this package.
#include "body/writeBlocks_amd64.s"
