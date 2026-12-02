package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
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

func solve_part_1(program string) int {
	distance_traveled := 0
	current_pos := 1

	for i := range len(program) {
		var target_pos int
		switch program[i] {
		case 'r':
			target_pos = 1
		case 'o':
			target_pos = 2
		case 'y':
			target_pos = 3
		case 'g':
			target_pos = 4
		case 'b':
			target_pos = 5
		case 'v':
			target_pos = 6
		}

		if target_pos < current_pos {
			distance_traveled += 6 - (current_pos - target_pos)
		} else if target_pos == current_pos {
			distance_traveled += 6
		} else {
			distance_traveled += (target_pos - current_pos)
		}

		current_pos = target_pos
	}

	return distance_traveled
}

func solve_part_2(program string) int {

	mapping := map[byte]int{
		'r': 1,
		'o': 2,
		'y': 3,
		'g': 4,
		'b': 5,
		'v': 6,
	}

	reverse_mapping := map[int]byte{
		1: 'r',
		2: 'o',
		3: 'y',
		4: 'g',
		5: 'b',
		6: 'v',
	}

	var ordering []byte

	// found := 0
	var current byte = 'r'
	found := 0

	for {
		for i := range len(program) {
			if mapping[program[i]] == mapping[current] {
				ordering = append(ordering, program[i])
			}

			if i == (len(program) - 1) {
				if mapping[current] == 1 {
					current = reverse_mapping[6]
				} else {
					current = reverse_mapping[(mapping[current]-1)%6]
				}
				found += 1
			}
		}

		if found == 6 {
			break
		}
	}

	program = string(ordering)
	// fmt.Println("Rearragned Program: ", program)

	return solve_part_1(program)
}

func main() {
	lines := parse_input_file()

	if lines == nil || len(lines) == 0 {
		return
	}

	program := lines[0]

	fmt.Println("Distance Travelled: ", solve_part_1(program))
	fmt.Println("Max Distance if Rearranged: ", solve_part_2(program))
}
