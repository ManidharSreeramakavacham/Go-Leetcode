package main

import "fmt"

func addBinary(a string, b string) string {
	if len(a) < len(b) {
		return addBinary(b, a)
	}
	diff := len(a) - len(b)
	for i := 0; i < diff; i++ {
		b = "0" + b
	}
	carry := "0"

	answer := ""

	for i := len(a) - 1; i >= 0; i-- {
		if a[i] == '1' && b[i] == '1' {
			if carry == "1" {
				answer = "1" + answer
				carry = "1"
			} else {
				answer = "0" + answer
				carry = "1"
			}
		} else if a[i] == '0' && b[i] == '0' {
			if carry == "1" {
				answer = "1" + answer
				carry = "0"
			} else {
				answer = "0" + answer
			}
		} else if a[i] != b[i] {
			if carry == "1" {
				answer = "0" + answer
				carry = "1"
			} else {
				answer = "1" + answer
			}
		}

	}
	if carry == "1" {
		answer = "1" + answer
	}

	return answer
}

func main() {
	a := "1010"
	b := "1011"
	fmt.Println(addBinary(a, b))
}
