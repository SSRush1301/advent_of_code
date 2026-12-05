package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
)

func parse_input_file() []string {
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

func get_instruction_count(barcode string) int {
	// split_barcode := strings.Split(barcode, "?")
	instruction_count := 0
	//No Letters Present so instruction set = 1
	if strings.Count(barcode, "?") == len(barcode) {
		return 1
	}

	//Pattern can be length of barcode at most
	for i := 1; i <= len(barcode)+1; i++ {
		pattern := make([]rune, i)

		//Gets set to false if pattern doesn't match
		found := true

		for j, char := range barcode {

			//Can be any color so ignore
			if char == '?' {
				continue
			}

			//Ex: if i = 3, j = 7, then idx = 1
			idx := j % i

			//First time character is found
			if pattern[idx] == 0 {
				pattern[idx] = char
			}

			//Slot is no longer unique --> bad pattern
			if char != pattern[idx] {
				found = false
			}
		}

		if found {
			instruction_count += i
			break
		}
	}

	return instruction_count
}

func solve_part_1(barcodes []string) int {

	full_count := 0

	for _, barcode := range barcodes {
		full_count += get_instruction_count(barcode)
	}

	return full_count
}

func solve_part_2(barcodes []string) int {
	large_barcode := strings.Join(barcodes, "")

	return get_instruction_count(large_barcode)
}

func main() {
	lines := parse_input_file()

	if lines == nil || len(lines) == 0 {
		return
	}

	barcodes := lines
	fmt.Println("Instruction Count (Part 1): ", solve_part_1(barcodes))
	fmt.Println("Instruction Count (Part 2): ", solve_part_2(barcodes))
}
