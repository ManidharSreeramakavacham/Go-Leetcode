package main

import "fmt"

func canMakeAP(arr []int) bool {
	n := len(arr)

	// Step 1: Bubble Sort
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if arr[j] > arr[j+1] {
				arr[j], arr[j+1] = arr[j+1], arr[j]
			}
		}
	}

	// Step 2: Compute expected difference
	diff := arr[1] - arr[0]

	// Step 3: Check all consecutive differences
	for i := 1; i < n-1; i++ {
		if arr[i+1]-arr[i] != diff {
			return false
		}
	}
	return true
}

func main() {
	arr := []int{3, 5, 1}
	fmt.Println(canMakeAP(arr))
}
