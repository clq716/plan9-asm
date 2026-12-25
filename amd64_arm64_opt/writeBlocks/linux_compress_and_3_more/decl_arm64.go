package xxhash

const (
	prime1V uint64 = 11400714785074694791
	prime2V uint64 = 14029467366897019727
	prime3V uint64 = 1609587929392839161
	prime4V uint64 = 9650029242287828579
	prime5V uint64 = 2870177450012600261
)

var primes = [...]uint64{prime1V, prime2V, prime3V, prime4V, prime5V}

type Digest struct {
	v1    uint64
	v2    uint64
	v3    uint64
	v4    uint64
	total uint64
	mem   [32]byte
	n     int
}

//go:noescape
func writeBlocks(s *Digest, b []byte) int
