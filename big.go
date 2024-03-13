package main

import (
	"fmt"
	"math/big"
)

// Test Big package

func BigNumbers() {
	var x big.Int
	fmt.Printf("Big x = %v\n", x)
	x.SetInt64(42)
	fmt.Printf("Big x (42) = %v\n", x)
	x.Not(&x)
	fmt.Printf("Big x (not) = %v\n", x)
	x.Not(&x)
	fmt.Printf("Big x (not not) = %v\n", x)

	y := big.NewInt(64)
	fmt.Printf("Big y = %v\n", y)
	x.Add(&x, y)
	fmt.Printf("Big x (x+y) = %v\n", x)
	x.Exp(&x, y, nil)
	fmt.Printf("Big x (x**y mod 0) = %v\n", x)
	fmt.Printf("Big x (x**y mod 0) = %s\n", x.String())
	fmt.Printf("Big x (x**y mod 0) binary = %s\n", x.Text(2))
	fmt.Printf("Big x (x**y mod 0) hex = %s\n", x.Text(16))
	fmt.Printf("Big x (x**y mod 0) trailing 0 bits = %d\n", x.TrailingZeroBits())
	fmt.Printf("Big x (x**y mod 0) bitlen = %d\n", x.BitLen())

	var z big.Int
	z.Exp(big.NewInt(2), big.NewInt(32), nil)
	fmt.Printf("Big z (2**32) = %s\n", z.String())
	fmt.Printf("Big z (2**32) binary = %s\n", z.Text(2))
	fmt.Printf("Big z (2**32) bitlent = %d\n", z.BitLen())

	a := big.NewInt(0b11001100)
	b := big.NewInt(0b11110000)
	var c big.Int
	c.And(a, b)
	fmt.Printf("%8s and \n%8s = \n--------\n%8s\n\n", a.Text(2), b.Text(2), c.Text(2))
	c.Xor(a, b)
	fmt.Printf("%8s xor \n%8s = \n--------\n%8s\n\n", a.Text(2), b.Text(2), c.Text(2))
}
