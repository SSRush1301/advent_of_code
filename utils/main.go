package utils

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
)

func ParseInputFile() []string {
	fs := flag.NewFlagSet("path", flag.ExitOnError)
	path := fs.String("path", "", "`path to input file`")
	if err := fs.Parse(os.Args[1:]); err != nil {
		fmt.Printf("error: %s", err)
		return nil
	}

	if *path == "" {
		fs.Usage()
		return nil
	}
	fmt.Printf("Using File Path: %s\n", *path)

	file, err := os.OpenFile(*path, os.O_RDONLY, 0644)
	if err != nil {
		log.Fatal(err)
	}

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
	}

	return lines
}
