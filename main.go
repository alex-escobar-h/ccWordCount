package main

import (
	"flag"
	"fmt"
	"os"
)

var (
	byteCount = flag.Bool("c", false, "Print byte size")
)

func ProcessFile(fileName string) {
	data, err := os.ReadFile(fileName)
	if err != nil {
		fmt.Println()
	}
	// TODO: Refactor
	if *byteCount {
		fmt.Println(GetByteCount(data))
	}
}

func GetByteCount(data []byte) int {
	return len(data)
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
