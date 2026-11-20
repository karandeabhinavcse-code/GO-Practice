package main

import "fmt"

func main() {

	a := 10
	b := 3

	// 1. ARITHMETIC OPERATORS
	fmt.Println("===== ARITHMETIC OPERATORS =====")
	fmt.Println("Addition:", a+b)
	fmt.Println("Subtraction:", a-b)
	fmt.Println("Multiplication:", a*b)
	fmt.Println("Division:", a/b)
	fmt.Println("Modulus:", a%b)

	// 2. ASSIGNMENT OPERATORS
	fmt.Println("\n===== ASSIGNMENT OPERATORS =====")

	x := 10

	x += 5
	fmt.Println("x += 5:", x)

	x -= 3
	fmt.Println("x -= 3:", x)

	x *= 2
	fmt.Println("x *= 2:", x)

	x /= 4
	fmt.Println("x /= 4:", x)

	x %= 3
	fmt.Println("x %= 3:", x)

	// 3. COMPARISON OPERATORS
	fmt.Println("\n===== COMPARISON OPERATORS =====")

	fmt.Println("a == b:", a == b)
	fmt.Println("a != b:", a != b)
	fmt.Println("a > b:", a > b)
	fmt.Println("a < b:", a < b)
	fmt.Println("a >= b:", a >= b)
	fmt.Println("a <= b:", a <= b)

	// 4. LOGICAL OPERATORS
	fmt.Println("\n===== LOGICAL OPERATORS =====")

	p := true
	q := false

	fmt.Println("AND:", p && q)
	fmt.Println("OR:", p || q)
	fmt.Println("NOT p:", !p)
	fmt.Println("NOT q:", !q)

	// 5. BITWISE OPERATORS
	fmt.Println("\n===== BITWISE OPERATORS =====")

	m := 5 // Binary: 0101
	n := 3 // Binary: 0011

	fmt.Println("Bitwise AND (&):", m&n)
	fmt.Println("Bitwise OR (|):", m|n)
	fmt.Println("Bitwise XOR (^):", m^n)
	fmt.Println("AND NOT (&^):", m&^n)
	fmt.Println("Left Shift (<<):", m<<1)
	fmt.Println("Right Shift (>>):", m>>1)

}
