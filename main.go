package main

import (
	"fmt"
	"os"
)

// code_complexity_predictor - Predict code complexity
func code_complexity_predictor(path string) {
	fmt.Println("========================================")
	fmt.Println("  Code-Complexity-Predictor")
	fmt.Println("  Predict code complexity")
	fmt.Println("========================================")
	fmt.Println()
	fmt.Println("Target:", path)
	fmt.Println("Processing...")
	fmt.Println("Done!")
}

func main() {
	path := "."
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	code_complexity_predictor(path)
}
