//go:build amd64 && !appengine
// +build amd64,!appengine

// Go ignores leading underscores in source filenames.
#include "_popcntMaskSliceAVX2_amd64.s"
