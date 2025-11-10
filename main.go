package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
	"unicode/utf8"
)

var (
	byteCountF      = flag.Bool("c", false, "Print byte size")
	lineCountF      = flag.Bool("l", false, "Print number of lines")
	wordCountF      = flag.Bool("w", false, "Print number of words")
	characterCountF = flag.Bool("m", false, "Print number of characters")
)

func main() {
	flag.Parse()
	args := flag.Args()

	var data []byte
	var err error
	var filename string

	if len(args) == 0 {
		// Read from stdin
		data, err = io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Println("Error reading stdin:", err)
			os.Exit(1)
		}
		filename = "" // omit filename in output
	} else {
		// Read from file
		filename = args[0]
		data, err = os.ReadFile(filename)
		if err != nil {
			fmt.Println("Error reading file:", err)
			os.Exit(1)
		}
	}

	handleFlag(data, filename)

}

func handleFlag(data []byte, filename string) {
	if *byteCountF {
		fmt.Printf("%d %s\n", GetByteCount(data), filename)
	} else if *lineCountF {
		fmt.Printf("%d %s\n", GetLineCount(data), filename)
	} else if *wordCountF {
		fmt.Printf("%d %s\n", GetWordCount(data), filename)
	} else if *characterCountF {
	} else {
		fmt.Printf("%d %d %d %s\n", GetLineCount(data), GetWordCount(data), GetByteCount(data), filename)
	}
}

func GetWordCount(data []byte) int {
	if len(data) == 0 {
		return 0
	}
	return len(bytes.Fields(data))
}

func GetCharacterCount(data []byte) int {
	if len(data) == 0 {
		return 0
	}
	return utf8.RuneCount(data)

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
