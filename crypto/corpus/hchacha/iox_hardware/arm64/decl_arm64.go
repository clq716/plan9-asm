package hardware

// hChaCha is HChaCha20 (draft-irtf-cfrg-xchacha, section 2.2): it runs the 20
// rounds of ChaCha20 on constants | key | nonce and writes state words 0-3 and
// 12-15 to dst without adding the initial state. It always reads 32 bytes of key
// and 16 bytes of nonce and writes 32 bytes to dst; the lengths are not checked.
// No alignment is needed, and dst may overlap the inputs.
//
//go:noescape
func hChaCha(key, nonce []byte, dst *byte)
