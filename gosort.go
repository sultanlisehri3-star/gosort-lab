// Sehri Sultanli 251ADB093
// Resources used: ChatGPT (implementation assistance; conversation link unavailable); Claude (lab walkthrough: https://claude.ai/share/ece49905-3021-45bd-9473-cb5380a74a42); A Tour of Go (https://go.dev/tour/); Concurrent Chunk Sorting in Go lab instructions, sections 3 and 6.
// AI (Claude): prompt "explain to what do ineed to do in this lab work and also i have a zip file".
// Link: https://claude.ai/share/ece49905-3021-45bd-9473-cb5380a74a42. Used to review the lab setup, requirements, and submission steps.

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

const (
	StudentName    = "Sehri"
	StudentSurname = "Sultanli"
	StudentID      = "251ADB093"
)

// AI (ChatGPT), prompt: "bunlari et" (the pasted lab requirements). See the resource note above.
// ChatGPT drafted the integer binary search to find the ceiling of the square root.
func ChunkCount(n int) int {
	if n <= 16 {
		return 4
	}

	low, high := 5, n
	for low < high {
		mid := low + (high-low)/2
		// mid*mid >= n, expressed without multiplying to avoid overflow.
		if mid > (n-1)/mid {
			high = mid
		} else {
			low = mid + 1
		}
	}
	return low
}

// AI (ChatGPT), prompt: "bunlari et" (the pasted lab requirements). See the resource note above.
// ChatGPT drafted the quotient-and-remainder split using the slice syntax from A Tour of Go.
func SplitChunks(nums []int, k int) [][]int {
	chunks := make([][]int, k)
	size, extra := len(nums)/k, len(nums)%k
	start := 0
	for i := range chunks {
		end := start + size
		if i < extra {
			end++
		}
		chunks[i] = nums[start:end:end]
		start = end
	}
	return chunks
}

// AI (ChatGPT), prompt: "bunlari et" (the pasted lab requirements). See the resource note above.
// ChatGPT drafted the two-index merge described in section 3 of the lab instructions.
func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}
	result = append(result, a[i:]...)
	return append(result, b[j:]...)
}

// AI (ChatGPT), prompt: "bunlari et" (the pasted lab requirements). See the resource note above.
// ChatGPT drafted the pairwise merge rounds to avoid repeatedly merging all earlier chunks.
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
	}
	if len(chunks) == 1 {
		return MergeTwo(chunks[0], nil)
	}

	for len(chunks) > 1 {
		next := make([][]int, 0, (len(chunks)+1)/2)
		for i := 0; i+1 < len(chunks); i += 2 {
			next = append(next, MergeTwo(chunks[i], chunks[i+1]))
		}
		if len(chunks)%2 != 0 {
			next = append(next, chunks[len(chunks)-1])
		}
		chunks = next
	}
	return chunks[0]
}

// AI (ChatGPT), prompt: "bunlari et" (the pasted lab requirements). See the resource note above.
// ChatGPT drafted the goroutine loop using the WaitGroup pattern from section 6 of the lab.
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1)
		go func(chunk []int) {
			defer wg.Done()
			sortFn(chunk)
		}(chunk)
	}
	wg.Wait()
}

// AI (ChatGPT), prompt: "bunlari et" (the pasted lab requirements). See the resource note above.
// ChatGPT drafted the pipeline with the input copy recommended in section 6 of the lab.
func ConcurrentSort(nums []int) []int {
	working := append([]int(nil), nums...)
	chunks := SplitChunks(working, ChunkCount(len(working)))
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// AI (ChatGPT), prompt: "bunlari et" (the pasted lab requirements). See the resource note above.
// ChatGPT drafted the line parser using TrimSpace and Atoi from section 6 of the lab.
func ParseNumbers(text string) ([]int, error) {
	numbers := []int{}
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		number, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		numbers = append(numbers, number)
	}
	return numbers, nil
}
