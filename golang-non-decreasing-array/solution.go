package main

// RemoveDuplicates removes duplicates from a sorted array in-place.
// It modifies the input array such that the first k elements contain
// the unique elements in order, and returns k (the count of unique elements).
//
// The remaining elements after position k can be any value.
//
// Time Complexity: O(n) where n is the length of the array
// Space Complexity: O(1) - only uses two pointers
//
// Example:
// Input: nums = [1,1,2]
// Output: 1 (num = 2, and length = 2)
// The array is modified to [1,2,_]
//
// Example:
// Input: nums = [0,0,1,1,1,2,2,3,3,4]
// Output: 5 (num = [0,1,2,3,4], and length = 5)
// The array is modified to [0,1,2,3,4,_,_,_,_,_]
func RemoveDuplicates(nums []int) int {
	if len(nums) == 0 {
		return 0
	}

	// i tracks the position where the next unique element should be placed
	i := 0

	// j iterates through the array starting from index 1
	for j := 1; j < len(nums); j++ {
		// If we find a new unique element (different from nums[i])
		if nums[j] != nums[i] {
			i++
			nums[i] = nums[j]
		}
	}

	// Return the count of unique elements (i + 1)
	return i + 1
}
