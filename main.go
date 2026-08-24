package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: complexity <source-file>")
		return
	}
	f, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	funcCount := 0
	maxDepth := 0
	currentDepth := 0
	totalLines := 0
	for scanner.Scan() {
		line := scanner.Text()
		totalLines++
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "func ") {
			funcCount++
		}
		depth := strings.Count(line, "\t")
		if depth > maxDepth {
			maxDepth = depth
		}
		if strings.Contains(trimmed, "if ") || strings.Contains(trimmed, "for ") || strings.Contains(trimmed, "switch ") {
			currentDepth++
		}
	}
	complexity := float64(funcCount) * math.Log(float64(totalLines+1)) * float64(maxDepth+1)
	fmt.Println("Code Complexity Analysis")
	fmt.Println("=======================")
	fmt.Printf("Functions:      %d\n", funcCount)
	fmt.Printf("Total lines:    %d\n", totalLines)
	fmt.Printf("Max depth:      %d\n", maxDepth)
	fmt.Printf("Branches:       %d\n", currentDepth)
	fmt.Printf("Complexity:     %.1f\n", complexity)
	if complexity > 50 {
		fmt.Println("Rating: HIGH - Consider refactoring")
	} else if complexity > 20 {
		fmt.Println("Rating: MEDIUM - Acceptable")
	} else {
		fmt.Println("Rating: LOW - Clean code")
	}
}