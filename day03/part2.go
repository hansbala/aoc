package main

import (
	"flag"
	"fmt"
	"maps"
	"os"
	"slices"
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
		board      = [][]string{}
		treeMap    = map[Coord]bool{}
		treeCoords = []Coord{}
		file       = string(fileBytes)
		r          = 0
	)
	for line := range strings.SplitSeq(file, "\n") {
		if len(line) == 0 {
			continue
		}
		board = append(board, []string{})
		c := 0
		for ch := range strings.SplitSeq(line, "") {
			board[r] = append(board[r], ch)
			if board[r][c] == "#" {
				treeMap[makeCoord(r, c)] = true
			}
			c++
		}
		r++
	}
	treeCoords = slices.Collect(maps.Keys(treeMap))
	seen := map[Square]bool{}

	for i, tree := range treeCoords {
		for _, otherTree := range treeCoords[i+1:] {
			dr := tree.r - otherTree.r
			dc := tree.c - otherTree.c
			// Perpendiculars will be (-dc, dr) and (dc, -dr)
			// First perpendicular:
			ok1 := treeMap[makeCoord(tree.r-dc, tree.c+dr)]
			ok2 := treeMap[makeCoord(otherTree.r-dc, otherTree.c+dr)]
			if ok1 && ok2 {
				// Valid.
				seen[makeSortedSquare(
					makeCoord(tree.r, tree.c),
					makeCoord(otherTree.r, otherTree.c),
					makeCoord(tree.r-dc, tree.c+dr),
					makeCoord(otherTree.r-dc, otherTree.c+dr),
				)] = true
			}
			// Second perpendicular
			ok1 = treeMap[makeCoord(tree.r+dc, tree.c-dr)]
			ok2 = treeMap[makeCoord(otherTree.r+dc, otherTree.c-dr)]
			if ok1 && ok2 {
				// Valid
				seen[makeSortedSquare(
					makeCoord(tree.r, tree.c),
					makeCoord(otherTree.r, otherTree.c),
					makeCoord(tree.r+dc, tree.c-dr),
					makeCoord(otherTree.r+dc, otherTree.c-dr),
				)] = true
			}
		}
	}
	fmt.Printf("Number of squares: %d\n", len(slices.Collect(maps.Keys(seen))))
}

type Square struct {
	first  Coord
	second Coord
	third  Coord
	fourth Coord
}

// Sorts coords so we can consistently represent squares.
func makeSortedSquare(first, second, third, fourth Coord) Square {
	coords := []Coord{first, second, third, fourth}
	slices.SortFunc(coords, func(a, b Coord) int {
		// Sort by row then column.
		if a.r == b.r {
			return a.c - b.c
		}
		return a.r - b.r
	})
	return Square{first: coords[0], second: coords[1], third: coords[2], fourth: coords[3]}
}

// 0-indexed.
type Coord struct {
	r int
	c int
}

func makeCoord(r int, c int) Coord {
	return Coord{r: r, c: c}
}
