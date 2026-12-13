// Nihad Ibadzada 251ADB064
// Resources used: supplied lab instructions; OpenAI Codex (ChatGPT), conversation link: TODO add this conversation's share URL.

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

const (
	StudentName    = "Nihad"
	StudentSurname = "Ibadzada"
	StudentID      = "251ADB064"
)

// AI resource: OpenAI Codex (ChatGPT).
// AI assistance used: implementation, explanations, and verification of this solution.
// Five questions and answers are recorded at the relevant functions below.
// Link: TODO add this conversation's share URL (also required on line 2).

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
func ChunkCount(n int) int {
	// AI question 1: "How do I calculate ceil(sqrt(n)) and keep at least four chunks?"
	// AI answer: Find the smallest integer k with k*k >= n, then keep a minimum
	// of four. For example, 16 gives four and 17 gives five. Binary search finds
	// that k using integer comparisons. Comparing through division avoids the
	// overflow that multiplying mid*mid could cause for very large inputs.
	if n <= 16 {
		return 4
	}
	// Find the smallest integer whose square is at least n.
	// Division avoids overflowing int when n is very large.
	low, high := 4, n
	for low < high {
		mid := low + (high-low)/2
		// n = quotient*mid + remainder. If mid equals the quotient,
		// its square reaches n only when the remainder is zero.
		if mid > n/mid || (mid == n/mid && n%mid == 0) {
			high = mid
		} else {
			low = mid + 1
		}
	}
	return low
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	// AI question 2: "How do I split a slice evenly without changing the original
	// numbers when I sort the chunks?"
	// AI answer: Give every chunk len(nums)/k values, then give one extra value
	// to the first len(nums)%k chunks. Ten values and four chunks give sizes
	// 3, 3, 2, 2. Subslices share their backing array, so ConcurrentSort must
	// copy the elements before calling SplitChunks and sorting the chunks.
	chunks := make([][]int, k)
	base, extra := len(nums)/k, len(nums)%k
	start := 0
	for i := range chunks {
		size := base
		if i < extra {
			size++
		}
		end := start + size
		// The third index caps capacity: appending cannot overwrite the next chunk.
		// Existing elements still share the input's backing array.
		chunks[i] = nums[start:end:end]
		start = end
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	// AI question 3: "How can I merge two sorted slices, then merge all the chunks?"
	// AI answer: Use one index per input, append the smaller current value to
	// a new result, and advance that index. Append any remaining values when
	// one input ends. Keep both values on ties. For many chunks, recursively
	// merge two halves and combine them with MergeTwo. Handle zero chunks
	// with an empty result and one chunk with a copy.
	merged := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			merged = append(merged, a[i])
			i++
		} else {
			merged = append(merged, b[j])
			j++
		}
	}
	merged = append(merged, a[i:]...)
	merged = append(merged, b[j:]...)
	return merged
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	// AI assistance: apply the balanced merging approach described in question 3.
	if len(chunks) == 0 {
		return []int{}
	}
	if len(chunks) == 1 {
		return MergeTwo(nil, chunks[0])
	}
	// Merge balanced halves so every number is copied O(log k) times.
	mid := len(chunks) / 2
	return MergeTwo(MergeAll(chunks[:mid]), MergeAll(chunks[mid:]))
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	// AI question 4: "How do I sort each chunk in its own goroutine and wait
	// until every chunk is finished?"
	// AI answer: Call wg.Add(1) before launching each goroutine. Inside it,
	// defer wg.Done() and call sortFn on that chunk. Call wg.Wait() after the
	// launch loop. Waiting inside the loop would make sorting sequential.
	// Chunks must refer to separate element ranges to avoid concurrent writes
	// to the same elements. Empty chunks still need a call to sortFn.
	// The supplied lab also demonstrates the WaitGroup pattern.
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1)
		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}
	wg.Wait()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	// AI assistance: copy the elements as explained in question 2, then use
	// ChunkCount -> SplitChunks -> SortChunks(chunks, SortChunk) -> MergeAll.
	copyNums := make([]int, len(nums))
	copy(copyNums, nums)
	chunks := SplitChunks(copyNums, ChunkCount(len(copyNums)))
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	// AI question 5: "How do I read signed integers, skip blank lines, and report
	// the correct line number when a value is invalid?"
	// AI answer: Split at newlines, trim each line with strings.TrimSpace,
	// skip empty lines, and convert the rest with strconv.Atoi. Use the original
	// line index plus one in the error, so blank lines still count. Atoi accepts
	// +5 and -7 and reports errors for invalid syntax or integer overflow.
	// The supplied lab also explains Split, TrimSpace, Atoi, and line numbering.
	var nums []int
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q: %w", i+1, line, err)
		}
		nums = append(nums, n)
	}
	return nums, nil
}
