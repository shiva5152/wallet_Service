package repository

import "sort"

// SortAccountIDsForLock returns account IDs sorted ascending for consistent lock order (deadlock avoidance).
func SortAccountIDsForLock(ids []int64) []int64 {
	out := make([]int64, len(ids))
	copy(out, ids)
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}
