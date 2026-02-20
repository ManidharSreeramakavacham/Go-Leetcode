package main

import "fmt"

func hasAlternatingBits(n int) bool {
	bits := []int{}

	for n > 0 {
		bits = append(bits, n%2)
		n = n / 2
	}

	for i := 0; i < len(bits)-1; i++ {
		if bits[i] == bits[i+1] {

			return false

		}
	}
	return true
}

func main() {
	n := 5
	result := hasAlternatingBits(n)
	fmt.Println("Does the binary representation of", n, "have alternating bits?", result)
}
