package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/dariodesilva/taskflow/internal/processor"
)

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "Usage: taskflow <input> <output> <width>")
		os.Exit(1)
	}

	input := os.Args[1]
	output := os.Args[2]

	targetWidth, err := strconv.Atoi(os.Args[3])
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error: width must be an integer")
		os.Exit(1)
	}

	err = processor.ProcessImage(input, output, targetWidth)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}

	fmt.Println("Image resized successfully!")
}
