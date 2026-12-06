package main

import (
	"fmt"
	"os"
	"strings"
)

const (
	R = "r"
	O = "o"
	Y = "y"
	G = "g"
	B = "b"
	V = "v"

	// cInputFile = "test-input.txt"
	cInputFile = "input.txt"
)

var (
	MASTER = []string{R, O, Y, G, B, V}
)

func main() {
	fileBytes, err := os.ReadFile(cInputFile)
	if err != nil {
		panic(err)
	}
	file := string(fileBytes)
	var (
		totalDistance = 0
		currPos       = 0
	)
	for nextTarget := range strings.SplitSeq(file, "") {
		if len(strings.Trim(nextTarget, "\n")) == 0 {
			continue
		}
		currDistance, nextPos := mustGetDistanceAndNextPos(
			currPos,
			nextTarget,
		)
		fmt.Printf("travels %d distance for %s\n", currDistance, nextTarget)
		currPos = nextPos
		totalDistance += currDistance
	}
	fmt.Println(totalDistance)
}

func mustGetDistanceAndNextPos(
	currPos int,
	target string,
) (int /*distance*/, int /*nextPos*/) {
	relativePos := currPos % len(MASTER)
	targetPos := -1
	for i, t := range MASTER {
		if t == target {
			targetPos = i
			break
		}
	}
	if targetPos == -1 {
		panic("target not found")
	}
	if targetPos > relativePos {
		return targetPos - relativePos, targetPos
	} else {
		return len(MASTER) - relativePos + targetPos, targetPos
	}
}
