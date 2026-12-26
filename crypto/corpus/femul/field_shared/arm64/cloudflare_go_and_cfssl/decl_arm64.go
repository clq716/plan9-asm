package field

// Element is a field element modulo 2^255-19 in five 51-bit limbs:
// l0 + l1*2^51 + l2*2^102 + l3*2^153 + l4*2^204.
type Element struct {
	l0 uint64
	l1 uint64
	l2 uint64
	l3 uint64
	l4 uint64
}

// feMul sets out = a * b modulo 2^255-19, with exactly the limbs of the amd64
// original and of feMulGeneric: the 128-bit column sums are carried twice, each
// time from all limbs at once. Limbs of a and b must be below 2^52, the
// result limbs are below 2^51 + 2^14 then. Limbs up to 2^54 still give the exact
// product, with result limbs below 2^51 + 2^15. out may alias a and b.
//
//go:noescape
func feMul(out *Element, a *Element, b *Element)
