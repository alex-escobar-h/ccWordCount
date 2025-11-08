package main

import (
	"flag"
	"fmt"
	"os"
)

var (
	byteCount = flag.Bool("c", false, "Print byte size")
	lineCount = flag.Bool("l", false, "Print number of lines")
)

func ProcessFile(fileName string) {
	data, err := os.ReadFile(fileName)
	if err != nil {
		fmt.Println("Error reading file: ", err)
		os.Exit(1)
	}
	// TODO: Refactor
	if *byteCount {
		fmt.Println(GetByteCount(data))
	} else if *lineCount {
		count := GetLineCount(data)
		fmt.Println(count)
	}

}

func GetByteCount(data []byte) int {
	return len(data)
}

func GetLineCount(data []byte) (count int) {
	// Handle empty file
	if len(data) == 0 {
		return 0
	}
	// Count the number of newline (\n) in the file
	for i := 0; i < len(data); i++ {
		if data[i] == '\n' {
			count++
		}
	}
	// Count the last line if the file doesnt end with newline
	if data[len(data)-1] != '\n' {
		count++
	}
	return
}

func main() {
	flag.Parse()
	args := flag.Args()
	if len(args) == 0 {
		fmt.Println("Usage: prog [flag] <filename>")
		os.Exit(1)
	}
	filename := args[0]
	ProcessFile(filename)
}
