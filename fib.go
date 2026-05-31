package main

import "math/big"

// FibRange returns Fibonacci values from 0 while count and limit allow.
func FibRange(terms int, limit *big.Int) []*big.Int {
	if terms <= 0 || limit == nil || limit.Sign() < 0 {
		return nil
	}
	capacity := terms
	if capacity > 256 {
		capacity = 256
	}
	values := make([]*big.Int, 0, capacity)
	a := big.NewInt(0)
	b := big.NewInt(1)
	for i := 0; i < terms; i++ {
		if a.Cmp(limit) > 0 {
			break
		}
		values = append(values, new(big.Int).Set(a))
		next := new(big.Int).Add(a, b)
		a.Set(b)
		b.Set(next)
	}
	return values
}
