package main

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

const (
	// cInputFile = "test-input.txt"
	cInputFile = "input.txt"
)

func main() {
	fileBytes, err := os.ReadFile(cInputFile)
	if err != nil {
		panic(err)
	}
	file := string(fileBytes)
	numToFreq := map[int]int{}
	for line := range strings.SplitSeq(file, "\n") {
		if len(line) == 0 {
			continue
		}
		num, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}
		numToFreq[num] += 1
	}
	sortedNums := slices.SortedFunc(
		maps.Keys(numToFreq),
		func(a int, b int) int {
			return numToFreq[a] - numToFreq[b]
		},
	)
	ans := 1
	for _, num := range sortedNums[0:3] {
		ans = ans * num
	}
	fmt.Println(ans)
}
