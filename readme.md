# ccWordCount

A simple Unix `wc` (word count) clone built in Go.

This project is based on the [Write Your Own wc Tool](https://codingchallenges.fyi/challenges/challenge-wc) coding challenge by John Crickett.

## Features

- Count bytes, lines, words, and characters in text files
- Support for reading from text files or stdin (pipes)
- Multiple command-line flags for different count types

## Installation

```bash
git clone https://github.com/yourusername/ccWordCount.git
cd ccWordCount
go build
```

## Usage

### Basic Usage (shows line, word, and byte count):

```bash
./ccWordCount file.txt
```

### Count specific metrics:

```bash
./ccWordCount -l file.txt # Line count
./ccWordCount -w file.txt # Word count
./ccWordCount -c file.txt # Byte count
./ccWordCount -m file.txt # Character count
```

### Read from stdin:

```bash
cat file.txt | ./ccWordCount -l
echo "hello world" | ./ccWordCount -w
```

## Flags

- `-l` : Print number of lines
- `-w` : Print number of words
- `-c` : Print byte count
- `-m` : Print character count
