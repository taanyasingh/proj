# Non-Decreasing Array - Remove Duplicates

## Problem Description

Given a sorted array in non-decreasing order that may contain duplicate elements, remove duplicates in-place and return the number of unique elements.

### Requirements
- Modify the array in-place (no extra space for another array)
- First `k` elements of the array should contain the unique elements in order
- Return the count of unique elements (`k`)
- The elements after position `k` can be anything (they will be ignored)

### Examples

**Example 1:**
```
Input: nums = [1,1,2]
Output: k = 2, nums = [1,2,_]
Explanation: The first 2 elements are unique [1,2]
```

**Example 2:**
```
Input: nums = [0,0,1,1,1,2,2,3,3,4]
Output: k = 5, nums = [0,1,2,3,4,_,_,_,_,_]
Explanation: The first 5 elements are unique [0,1,2,3,4]
```

## Solution Approach

### Algorithm: Two-Pointer Technique

1. **Initialize:** Use pointer `i = 0` to track where the next unique element should be placed
2. **Iterate:** Use pointer `j` starting from index 1 to traverse the array
3. **Compare:** When `nums[j] != nums[i]`:
   - Increment `i`
   - Place `nums[j]` at position `i`
4. **Return:** `i + 1` (the count of unique elements)

### Code
```go
func RemoveDuplicates(nums []int) int {
    if len(nums) == 0 {
        return 0
    }

    i := 0
    for j := 1; j < len(nums); j++ {
        if nums[j] != nums[i] {
            i++
            nums[i] = nums[j]
        }
    }
    return i + 1
}
```

## Complexity Analysis

- **Time Complexity:** O(n) - Single pass through the array
- **Space Complexity:** O(1) - Only uses two pointers, no extra space

## Testing

Run the tests with:
```bash
go test -v
```

Run the program with examples:
```bash
go run .
```

## Test Cases

The solution includes comprehensive test cases covering:
- Arrays with duplicates
- Arrays without duplicates
- Arrays with all same elements
- Empty arrays
- Single element arrays
- Arrays with negative numbers
- Large arrays with many duplicates
