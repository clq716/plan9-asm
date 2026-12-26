//go:build linux && amd64 && !tinygo

// Rebind the static symbol start, which the corpus slice of addrOfStart references but
// does not carry, to the package symbol of the same name provided by the test,
// so the function links and its result can be compared against a known
// address. No instruction is added, removed or changed.
#define start ·start
#include "../addrOfStart_amd64.s"
