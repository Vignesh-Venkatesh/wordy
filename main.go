package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Options struct {
	bytes bool
	lines bool
	words bool
}

// number of lines
func lines(file string) int64 {
	f, err := os.Open(file)
	if err != nil {
		fmt.Printf("wordy: %s: No such file", file)
		return -1
	}
	defer f.Close()

	reader := bufio.NewReader(f)

	var numLines int64
	for {
		_, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		numLines += 1
	}

	return numLines
}

// number of bytes
func bytes(file string) int64 {
	fileInfo, err := os.Stat(file)
	if err != nil {
		fmt.Printf("wordy: %s: No such file", file)
		return -1
	}

	return fileInfo.Size()
}

// display info
func displayInfo(files []string, options Options) {
	for _, file := range files {
		var output string

		// bytes
		if options.bytes {
			output += fmt.Sprintf(" %d ", bytes(file))
		}

		// lines
		if options.lines {
			output += fmt.Sprintf(" %d ", lines(file))
		}

		output += fmt.Sprintf("%s\n", file)
		fmt.Print(output)
	}
}

func main() {
	args := os.Args[1:]

	options := Options{}
	files := []string{}

	// parsing arguments
	for _, arg := range args {
		if strings.HasPrefix(arg, "-") {
			switch arg {
			case "-c":
				options.bytes = true
			case "-w":
				options.words = true
			case "-l":
				options.lines = true
			}
		} else {
			files = append(files, arg)
		}
	}

	// default option if no flags provided
	// setting all info to be true
	if !options.bytes && !options.lines && !options.words {
		options.bytes = true
		options.lines = true
		options.words = true
	}

	displayInfo(files, options)

}
