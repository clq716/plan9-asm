package xxhash

const (
	prime1 uint64 = 11400714785074694791
	prime2 uint64 = 14029467366897019727
	prime3 uint64 = 1609587929392839161
	prime4 uint64 = 9650029242287828579
	prime5 uint64 = 2870177450012600261
)

var primes = [...]uint64{prime1, prime2, prime3, prime4, prime5}

//go:noescape
func Sum64(b []byte) uint64
