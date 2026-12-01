package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
)

func main() {

	fs := flag.NewFlagSet("path", flag.ExitOnError)
	path := fs.String("path", "", "`path to input file`")
	if err := fs.Parse(os.Args[1:]); err != nil {
		fmt.Printf("error: %s", err)
		return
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

	var nums []int

	for i := range lines {
		fmt.Printf("%s\n", lines[i])
		digit, err := strconv.Atoi(lines[i])
		if err != nil {
			log.Fatal(err)
		}
		nums = append(nums, digit)
	}

	if file == nil {
		nums = []int{57, 57, 55, 57, 76, 78, 57, 45, 43, 76, 43, 78, 57, 45, 57, 76, 43, 43, 76}
	}

	list := nums
	counts := make(map[int]int)

	for i := 0; i < len(list); i++ {
		counts[list[i]] += 1
	}

	for key, value := range counts {
		fmt.Println("Key:", key, "Value:", value)
	}

	keys := make([]int, 0, len(counts))

	for key := range counts {
		keys = append(keys, key)
	}

	//sort.SliceStable is just sort.Slice but keeps equal elements in original order
	sort.SliceStable(keys, func(i, j int) bool {
		return counts[keys[i]] > counts[keys[j]]
	})

	fmt.Println(keys)

	num1 := keys[0]
	num2 := keys[1]
	num3 := keys[2]

	product := num1 * num2 * num3

	fmt.Println("Product", product)

}
