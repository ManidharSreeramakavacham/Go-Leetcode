package main

import "fmt"

func twoSum(nums []int, target int) []int {
	for i := 0; i < len(nums); i++ {
		for j := i + 1; j < len(nums); j++ {
			if nums[i]+nums[j] == target {
				return []int{i, j}
			}
		}
	}
	return nil
}

func main() {
	nums := []int{2, 7, 11, 15}
	target := 9
	result := twoSum(nums, target)
	fmt.Println("Indices of the two numbers that sum to target:", result)

	nums1 := []int{3, 2, 4}
	target1 := 6
	result1 := twoSum(nums1, target1)
	fmt.Println("Indices of the two numbers that sum to target:", result1)

	nums2 := []int{3, 3}
	target2 := 6
	result2 := twoSum(nums2, target2)
	fmt.Println("Indices of the two numbers that sum to target:", result2)
}
