package runtime

// testSPWrite has a frame of 16 KB, so that a small stack must grow in its
// prologue, and writes the stack pointer (its own value, rounded down to 16
// bytes, and then the old one). It serves to test tracebacks through such a
// function.
func testSPWrite()
