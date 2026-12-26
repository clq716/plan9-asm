package gorgonia

// divmod returns the quotient a/b, truncated toward zero, and the remainder a%b.
// The smallest int divided by -1 gives itself and 0. b == 0 panics with the
// runtime error "integer divide by zero", as on amd64.
func divmod(a, b int) (q, r int)

// divideByZero is reached from divmod: the arm64 division does not trap.
func divideByZero() {
	var zero int
	_ = 1 / zero
}
