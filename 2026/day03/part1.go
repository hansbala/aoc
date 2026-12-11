package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	inputFile := flag.String("file", "", "Input file to parse")
	flag.Parse()

	if len(*inputFile) == 0 {
		panic("input file must be defined")
	}

	fileBytes, err := os.ReadFile(*inputFile)
	if err != nil {
		panic(err)
	}
	var (
		board   = [][]string{}
		file    = string(fileBytes)
		lineIdx = 0
	)
	for line := range strings.SplitSeq(file, "\n") {
		if len(line) == 0 {
			continue
		}
		board = append(board, []string{})
		for c := range strings.SplitSeq(line, "") {
			board[lineIdx] = append(board[lineIdx], c)
		}
		lineIdx++
	}
	total := 0
	for r := range len(board) {
		for c := range len(board[r]) {
			if board[r][c] != "#" {
				continue
			}
			total += countSquares(board, r, c)
		}
	}
	fmt.Printf("Total Squares: %d\n", total)
}

func countSquares(board [][]string, startR int, startC int) int {
	res := 0
	for c := startC + 1; c < len(board[startR]); c++ {
		if board[startR][c] == "#" {
			delta := c - startC
			if startR+delta >= len(board) {
				continue
			}
			if board[startR+delta][startC] == "#" && board[startR+delta][c] == "#" {
				// fmt.Printf(
				// 	"Square coords: (%d, %d), (%d, %d), (%d, %d), (%d, %d)\n",
				// 	startR, startC,
				// 	startR, c,
				// 	startR+delta, startC,
				// 	startR+delta, c,
				// )
				res++
			}
		}
	}
	return res
}
