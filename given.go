
import "sort"

// SortChunk sorts one chunk in place, in ascending order.
// Pass it to SortChunks from ConcurrentSort.
func SortChunk(chunk []int) {
	sort.Ints(chunk)
}
