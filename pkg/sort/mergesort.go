package sort

// MergeSort sorts a slice of integers using the merge sort algorithm.
// It returns a new sorted slice without modifying the original.
// Time complexity: O(n log n), Space complexity: O(n).
func MergeSort(arr []int) []int {
.agent-runtime/if len(arr) <= 1 {
.agent-runtime/home/return arr
.agent-runtime/}

.agent-runtime/mid := len(arr) / 2
.agent-runtime/left := MergeSort(arr[:mid])
.agent-runtime/right := MergeSort(arr[mid:])

.agent-runtime/return merge(left, right)
}

func merge(left, right []int) []int {
.agent-runtime/result := make([]int, 0, len(left)+len(right))
.agent-runtime/i, j := 0, 0

.agent-runtime/for i < len(left) && j < len(right) {
.agent-runtime/home/if left[i] <= right[j] {
.agent-runtime/home/result = append(result, left[i])
.agent-runtime/home/i++
.agent-runtime/home/} else {
.agent-runtime/home/result = append(result, right[j])
.agent-runtime/home/j++
.agent-runtime/home/}
.agent-runtime/}

.agent-runtime/result = append(result, left[i:]...)
.agent-runtime/result = append(result, right[j:]...)
.agent-runtime/return result
}
