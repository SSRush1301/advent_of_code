package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"advent_of_code/utils"
)

type Conversion struct {
	Converter func(int, int) int
	Transform func(int, int, int) int
	Value     int
}

func getOpsConversions(input string) ([]Conversion, []int) {
	splits := strings.Split(strings.ReplaceAll(strings.ReplaceAll(input, "[", ""), " ", ""), "]")
	total_ops := len(splits) - 1
	ops := make([]Conversion, total_ops)
	var starts []int

	for i := range splits {
		if len(splits[i]) == 1 {
			fmt.Println("Found Button Pressed", splits[i])

			ops[i].Converter = button_pressed
			ops[i].Transform = transform
			conv_val, err := strconv.Atoi(splits[i])

			if err != nil {
				fmt.Println("Error:", err)
				return nil, nil
			}
			ops[i].Value = conv_val

			if !slices.Contains(starts, conv_val) {
				starts = append(starts, (conv_val*10)+i)
			}

			starts = append(starts, conv_val)
			fmt.Println("New Op: ", ops[i])
		} else if len(splits[i]) == 3 {
			fmt.Println("Found Octal", splits[i])
			ops[i].Converter = convert_to_octal
		} else if strings.Contains(splits[i], "->") {
			fmt.Println("Found Transform", splits[i])

			ops[i].Transform = transform
			conv_val, err := strconv.Atoi(strings.ReplaceAll(splits[i], "->", ""))

			if err != nil {
				fmt.Println("Error: ", err)
				return nil, nil
			}

			ops[i].Value = conv_val
		} else if strings.Contains(splits[i], "bksp") {
			fmt.Println("Found Backspace", splits[i])

			ops[i].Converter = backspace
		} else if strings.Contains(splits[i], "/") {
			fmt.Println("Found Division", splits[i])

			ops[i].Converter = divide
			conv_val, err := strconv.Atoi(strings.ReplaceAll(splits[i], "/", ""))

			if err != nil {
				fmt.Println("Error:", err)
				return nil, nil
			}

			ops[i].Value = conv_val
		} else if strings.Contains(splits[i], "*") {
			fmt.Println("Found Multiply", splits[i])

			ops[i].Converter = multiply
			conv_val, err := strconv.Atoi(strings.ReplaceAll(splits[i], "*", ""))

			if err != nil {
				fmt.Println("Error:", err)
				return nil, nil
			}

			ops[i].Value = conv_val
		}
	}

	return ops, starts
}

func solve_part_2(input string) int {
	ops, _ := getOpsConversions(input)
	results := map[int]int{}
	results[0] = 1
	total := 0

	queue := []int{0}
	for len(queue) != 0 {
		t := queue[0]
		queue = queue[1:]

		for _, op := range ops {
			num := press_button(op, t)
			if num > 9999 {
				continue
			}

			if results[num] == 0 {
				queue = append(queue, num)
				total += num
			}

			results[num]++
		}
	}

	return total
}

func solve_part_1(input string) int {

	ops, _ := getOpsConversions(input)
	var results []int

	for i := range len(ops) {
		for j := range len(ops) {
			for k := range len(ops) {
				var program []Conversion
				program = append(program, ops[i])
				program = append(program, ops[j])
				program = append(program, ops[k])
				result := calculate_program(program)
				if slices.Contains(results, result) {
					continue
				} else {
					results = append(results, result)
				}
			}

			var program2 []Conversion
			program2 = append(program2, ops[i])
			program2 = append(program2, ops[j])
			result := calculate_program(program2)
			if slices.Contains(results, result) {
				continue
			} else {
				results = append(results, result)
			}
		}

		var program3 []Conversion
		program3 = append(program3, ops[i])
		result := calculate_program(program3)
		if slices.Contains(results, result) {
			continue
		} else {
			results = append(results, result)
		}
	}

	final_result := 0
	fmt.Println("Results: ", results)

	for num := range len(results) {
		final_result += results[num]
	}

	return final_result
}

func press_button(op Conversion, input int) int {

	if nil != op.Converter {
		input = op.Converter(input, op.Value)
	} else if nil != op.Transform {
		src := op.Value / 10
		dest := op.Value - (src * 10)
		input = op.Transform(input, src, dest)
	}

	return input
}

func calculate_program(ops []Conversion) int {
	start := 0

	for _, Conversion := range ops {
		// if i == 0 {
		// 	start = Conversion.Value
		// 	continue
		// }

		if nil != Conversion.Converter {
			start = Conversion.Converter(start, Conversion.Value)
		} else if nil != Conversion.Transform {
			src := Conversion.Value / 10
			dest := Conversion.Value - (src * 10)
			start = Conversion.Transform(start, src, dest)
		}
	}
	return start
}

func divide(num int, conv_val int) int {
	if num == 0 {
		return 0
	}
	return num / conv_val
}

func multiply(num int, conv_val int) int {
	return num * conv_val
}

func transform(num int, src int, dest int) int {
	transformed_val, err := strconv.Atoi(strings.ReplaceAll(strconv.Itoa(num), strconv.Itoa(src), strconv.Itoa(dest)))

	if err != nil {
		fmt.Println("Error:", err)
		return -1
	}

	return transformed_val
}

func backspace(num int, _ int) int {
	if num == 0 {
		return 0
	}

	return num / 10
}

func button_pressed(num int, conv_val int) int {
	num *= 10
	num += conv_val
	return num
}

func convert_to_octal(num int, _ int) int {
	octalStr := strconv.FormatInt(int64(num), 8)
	octal, err := strconv.Atoi(octalStr)

	if err != nil {
		fmt.Println("Error:", err)
		return -1
	}

	return octal
}

func main() {
	lines := utils.ParseInputFile()

	for _, line := range lines {
		fmt.Println("Input: ", line, "\tResult: ", solve_part_1(line))
		fmt.Println("Input: ", line, "\tResult: ", solve_part_2(line))
	}
}

/*
Notes:

[A] 0 --> A, OR A -->AA

[*A] X * A, 0 * 11 = 0, 123 [*11] = 1353

[/A] X / A, 118 [/7] = 16, 16 [/7] = 2

[A->B] 101 [1->8] = 808

[oct] 123 [oct] = 173, 173 [oct] = 255

[bksp] 56 [bksp] = 5, 323 [bksp] = 32
*/
