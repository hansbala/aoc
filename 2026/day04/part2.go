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

	barcodeBuilder := strings.Builder{}
	for part := range strings.SplitSeq(string(fileBytes), "\n") {
		if len(part) == 0 {
			continue
		}
		barcodeBuilder.WriteString(part)
	}
	barcode := barcodeBuilder.String()

	for k := 1; k <= len(barcode); k++ {
		if isMinimum(k, barcode) {
			fmt.Println(k)
			break
		}
	}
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
