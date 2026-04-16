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

// number of words
func words(file string) (int64, error) {
	f, err := os.Open(file)
	if err != nil {
		err := fmt.Errorf("\nwordy: %s: No such file", file)
		return -1, err
	}
	defer f.Close()

	reader := bufio.NewReader(f)

	var numWords int64

	for {
		line, err := reader.ReadString('\n')

		words := strings.Fields(line)
		numWords += int64(len(words))

		if err != nil {
			break
		}
	}

	return numWords, nil
}

// number of lines
func lines(file string) (int64, error) {
	f, err := os.Open(file)
	if err != nil {
		err := fmt.Errorf("\nwordy: %s: No such file", file)
		return -1, err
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

	return numLines, nil
}

// number of bytes
func bytes(file string) (int64, error) {
	fileInfo, err := os.Stat(file)
	if err != nil {
		err := fmt.Errorf("\nwordy: %s: No such file", file)
		return -1, err
	}

	return fileInfo.Size(), nil
}

// display info
func displayInfo(files []string, options Options) {
	for _, file := range files {
		bytesCount, err := bytes(file)
		linesCount, err := lines(file)
		wordsCount, err := words(file)
		if err != nil {
			fmt.Printf("%s: %v\n", file, err)
			continue
		}

		if options.lines {
			fmt.Printf("%d ", linesCount)
		}
		if options.words {
			fmt.Printf("%d ", wordsCount)
		}
		if options.bytes {
			fmt.Printf("%d ", bytesCount)
		}

		fmt.Printf("%s\n", file)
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
