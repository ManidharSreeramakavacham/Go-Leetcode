package main

import "fmt"

func isPalindrome(x int) bool {
	// Step 1: Negative numbers are not palindrome
	if x < 0 {
		return false
	}

	// Step 2: Numbers ending with 0 (except 0 itself) are not palindrome
	if x != 0 && x%10 == 0 {
		return false
	}

	// Step 3: Extract digits into an array
	digits := []int{}

	for x > 0 {
		digit := x % 10
		digits = append(digits, digit)
		x = x / 10
	}

	// Step 4: Two-pointer comparison
	left := 0
	right := len(digits) - 1

	for left < right {
		if digits[left] != digits[right] {
			return false
		}
		left++
		right--
	}

	return true
}

func main() {
	b := isPalindrome(121)
	fmt.Println(b)
}
