package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	filePath := flag.String("file", "", "Input file path")
	flag.Parse()

	if len(*filePath) == 0 {
		panic("input file must be defined")
	}

	fileBytes, err := os.ReadFile(*filePath)
	if err != nil {
		panic(err)
	}

	file := string(fileBytes)
	total := 0
	for barcode := range strings.SplitSeq(file, "\n") {
		// fmt.Println("----------")
		// fmt.Println(barcode)
		if len(barcode) == 0 {
			continue
		}
		for k := 1; k <= len(barcode); k++ {
			isMin := isMinimum(k, barcode)
			// fmt.Printf("k: %d -> %t\n", k, isMin)
			if isMin {
				total += k
				break
			}
		}
	}
	fmt.Printf("Total: %d\n", total)
}

func isMinimum(k int, barcode string) bool {
	slots := []string{}
	for range k {
		slots = append(slots, "")
	}
	for i, color := range strings.Split(barcode, "") {
		if color == "?" {
			continue
		}
		slot := i % k
		if slots[slot] != "" && slots[slot] != color {
			return false
		}
		slots[slot] = color
	}
	return true
}
