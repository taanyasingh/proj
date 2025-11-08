package main

import (
	"fmt"
)

func main() {
	// Example 1: Simple array with duplicates
	fmt.Println("Example 1: Remove duplicates from [1,1,2]")
	nums1 := []int{1, 1, 2}
	k1 := RemoveDuplicates(nums1)
	fmt.Printf("Result: k = %d, array = %v\n", k1, nums1[:k1])
	fmt.Println()

	// Example 2: Larger array with multiple duplicates
	fmt.Println("Example 2: Remove duplicates from [0,0,1,1,1,2,2,3,3,4]")
	nums2 := []int{0, 0, 1, 1, 1, 2, 2, 3, 3, 4}
	k2 := RemoveDuplicates(nums2)
	fmt.Printf("Result: k = %d, array = %v\n", k2, nums2[:k2])
	fmt.Println()

	// Example 3: Array with no duplicates
	fmt.Println("Example 3: Remove duplicates from [1,2,3,4,5]")
	nums3 := []int{1, 2, 3, 4, 5}
	k3 := RemoveDuplicates(nums3)
	fmt.Printf("Result: k = %d, array = %v\n", k3, nums3[:k3])
	fmt.Println()

	// Example 4: Array with all same elements
	fmt.Println("Example 4: Remove duplicates from [1,1,1,1]")
	nums4 := []int{1, 1, 1, 1}
	k4 := RemoveDuplicates(nums4)
	fmt.Printf("Result: k = %d, array = %v\n", k4, nums4[:k4])
	fmt.Println()

	// Example 5: Array with negative numbers
	fmt.Println("Example 5: Remove duplicates from [-1,-1,0,0,1,1,2]")
	nums5 := []int{-1, -1, 0, 0, 1, 1, 2}
	k5 := RemoveDuplicates(nums5)
	fmt.Printf("Result: k = %d, array = %v\n", k5, nums5[:k5])
}
