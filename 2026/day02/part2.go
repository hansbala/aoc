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
	MASTER   = []string{R, O, Y, G, B, V}
)

func main() {
	fileBytes, err := os.ReadFile(cInputFile)
	if err != nil {
		panic(err)
	}
	instructions := string(fileBytes)
	waypointFreq := map[string]int{}
	for instruction := range strings.SplitSeq(instructions, "") {
		if len(strings.Trim(instruction, "\n")) == 0 {
			continue
		}
		waypointFreq[instruction] += 1
	}

	var (
		newInstructions = strings.Builder{}
		currInstruction = "r"
	)
	for range len(instructions) - 1 {
		nextInstruction := mustGetNextIns(currInstruction, waypointFreq)

		newInstructions.WriteString(nextInstruction)
		waypointFreq[nextInstruction]--
		currInstruction = nextInstruction
	}
	fmt.Println(findTotalDistanceTravelled(newInstructions.String()))
}

func mustGetNextIns(currIns string, waypointFreq map[string]int) string {
	currPos := -1
	for i, t := range MASTER {
		if t == currIns {
			currPos = i
			break
		}
	}
	if currPos == -1 {
		panic("could not determine current position")
	}
	i := currPos
	for {
		if waypointFreq[MASTER[i]] > 0 {
			return MASTER[i]
		}
		i--
		if i < 0 {
			i = len(MASTER) - 1
		}
	}
}

func findTotalDistanceTravelled(instructions string) int {
	var (
		totalDistance = 0
		currPos       = 0
	)
	for nextTarget := range strings.SplitSeq(instructions, "") {
		if len(strings.Trim(nextTarget, "\n")) == 0 {
			continue
		}
		currDistance, nextPos := mustGetDistanceAndNextPos(
			currPos,
			nextTarget,
		)
		// fmt.Printf("travels %d distance for %s\n", currDistance, nextTarget)
		currPos = nextPos
		totalDistance += currDistance
	}
	return totalDistance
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
