package lscq

type uint128 struct {
	val0 uint64
	val1 uint64
}

func loadUint128(addr *uint128) (val uint128)
