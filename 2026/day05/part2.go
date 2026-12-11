package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func main() {
	filePath := flag.String("file", "", "Input file path")
	flag.Parse()

	if len(*filePath) == 0 {
		panic("input file path must be defined")
	}

	fileBytes, err := os.ReadFile(*filePath)
	if err != nil {
		panic(err)
	}

	buttons := []string{}
	file := string(fileBytes)
	for buttonContainer := range strings.SplitSeq(file, " ") {
		button := strings.Trim(strings.Trim(buttonContainer, "\n"), "[]")
		buttons = append(buttons, button)
	}

	visited := map[int]bool{0: true}
	q := []int{0}
	for len(q) > 0 {
		top := q[0]
		q = q[1:]

		for _, button := range buttons {
			num := calculate(top, button)
			if len(strconv.Itoa(num)) > 4 {
				continue
			}
			if ok := visited[num]; ok {
				continue
			}
			q = append(q, num)
			visited[num] = true
		}
	}

	sum := 0
	for num := range visited {
		sum += num
	}
	fmt.Printf("Sum: %d\n", sum)
}

func calculate(screen int, button string) int {
	// [*A]
	if strings.HasPrefix(button, "*") {
		num, err := strconv.Atoi(string(button[1:]))
		if err != nil {
			panic(fmt.Sprintf("[*A] case parsing failed: %v", err))
		}
		return screen * num
	}
	// [/A]
	if strings.HasPrefix(button, "/") {
		num, err := strconv.Atoi(string(button[1:]))
		if err != nil {
			panic(fmt.Sprintf("[*A] case parsing failed: %v", err))
		}
		return screen / num
	}
	// [A->B]
	if strings.Contains(button, "->") {
		dashIdx := strings.Index(button, "-")
		firstNum := button[:dashIdx]
		secondNum := button[dashIdx+2:]
		newScreen, err := strconv.Atoi(
			strings.ReplaceAll(
				strconv.Itoa(screen),
				firstNum,
				secondNum,
			),
		)
		if err != nil {
			panic(fmt.Sprintf("[A->B] replacement failed: %v", err))
		}
		return newScreen
	}
	// [oct]
	if button == "oct" {
		newScreen, err := strconv.Atoi(strconv.FormatInt(int64(screen), 8))
		if err != nil {
			panic(fmt.Sprintf("[oct] failed with error: %v", err))
		}
		return newScreen
	}
	// [bksp]
	if button == "bksp" {
		// Single digit
		if screen/10 == 0 {
			return 0
		}
		// Multi-digit so return screen[:screenLen]
		screenLen := len(strconv.Itoa(screen))
		newScreen, err := strconv.Atoi(strconv.Itoa(screen)[:screenLen-1])
		if err != nil {
			panic(fmt.Sprintf("[bksp] failed: %v", err))
		}
		return newScreen
	}
	// [A]
	num, err := strconv.Atoi(button)
	if err != nil {
		panic(fmt.Sprintf("[A] case parsing failed: %v", err))
	}
	return screen*int(math.Pow(float64(10), float64(len(button)))) + num
}
