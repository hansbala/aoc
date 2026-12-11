package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"strings"
)

func main() {
	filePath := flag.String("file", "", "Input file path")
	flag.Parse()

	if len(*filePath) == 0 {
		panic("input file path is required")
	}

	fileBytes, err := os.ReadFile(*filePath)
	if err != nil {
		panic(err)
	}
	file := string(fileBytes)

	// Parse graph.
	graph := map[string]map[string]bool{}
	for line := range strings.SplitSeq(file, "\n") {
		if len(line) == 0 {
			continue
		}
		dashIdx := strings.Index(line, "-")
		node := line[:dashIdx]
		for connection := range strings.SplitSeq(line[dashIdx+1:], ",") {
			if graph[node] == nil {
				graph[node] = map[string]bool{}
			}
			if graph[connection] == nil {
				graph[connection] = map[string]bool{}
			}
			graph[node][connection] = true
			graph[connection][node] = true
		}
	}

	// Compute each node's distance away to the farthest node.
	nodeToMaxDist := map[string]int{}
	for node := range graph {
		distances := bfs(graph, node)
		maxDist := math.MinInt
		for _, currDist := range distances {
			if currDist > maxDist {
				maxDist = currDist
			}
		}
		nodeToMaxDist[node] = maxDist
	}

	// Middle node has minimum distance to it's farthest node.
	minNode := ""
	minDist := math.MaxInt
	for node, currDist := range nodeToMaxDist {
		if currDist < minDist {
			minDist = currDist
			minNode = node
		}
	}
	fmt.Println(minNode)
}

func bfs(
	graph map[string]map[string]bool,
	source string,
) map[string]int {
	visited := map[string]bool{source: true}
	res := map[string]int{source: 0}
	q := []BfsNode{mkBfsNode(source, 0)}
	for len(q) > 0 {
		curr := q[0]
		q = q[1:]

		for next := range graph[curr.node] {
			if ok := visited[next]; ok {
				continue
			}
			q = append(q, mkBfsNode(next, curr.dist + 1))
			res[next] = curr.dist + 1
			visited[next] = true
		}
	}
	return res
}

type BfsNode struct {
	node string
	dist int
}

func mkBfsNode(node string, dist int) BfsNode {
	return BfsNode{node: node, dist: dist}
}
