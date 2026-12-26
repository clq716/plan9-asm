//go:build arm64 || plan9_record

// Origin: the plain Go code from cloudflare/circl, dh/csidh/fp511_generic.go (BSD-3-Clause).

package csidh

func portWords(p *fp) []uint64 { return p[:8] }

// The plain Go code below follows the generic code of cloudflare/circl (BSD-3-Clause), with the loops unrolled.
func portGo(x, y *fp, choice uint8) {
	m := -uint64(choice)
	t0 := m & (x[0] ^ y[0])
	x[0] ^= t0
	y[0] ^= t0
	t1 := m & (x[1] ^ y[1])
	x[1] ^= t1
	y[1] ^= t1
	t2 := m & (x[2] ^ y[2])
	x[2] ^= t2
	y[2] ^= t2
	t3 := m & (x[3] ^ y[3])
	x[3] ^= t3
	y[3] ^= t3
	t4 := m & (x[4] ^ y[4])
	x[4] ^= t4
	y[4] ^= t4
	t5 := m & (x[5] ^ y[5])
	x[5] ^= t5
	y[5] ^= t5
	t6 := m & (x[6] ^ y[6])
	x[6] ^= t6
	y[6] ^= t6
	t7 := m & (x[7] ^ y[7])
	x[7] ^= t7
	y[7] ^= t7
}
