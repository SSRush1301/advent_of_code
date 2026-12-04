package main

import (
	"fmt"
)

func solve_part_1(train_map string) int {
	fmt.Printf("Train Map: \n%s", train_map)
	row_count := 0
	// col_pos := 0

Loop:
	for idx := range len(train_map) {
		switch train_map[idx] {
		case '\n':
			break Loop
		case '.':
			// digitized_map[row_pos][col_pos] = 0
			// col_pos += 1
			row_count += 1
		case '#':
			// digitized_map[row_pos][col_pos] = 1
			// col_pos += 1
			row_count += 1
		}
	}

	digitized_map := make([]int, (row_count * row_count))
	fmt.Println("Map Length:", len(digitized_map))
	fmt.Println("Train Length:", len(train_map))
	digit_idx := 0
	for idx := range len(train_map) {
		switch train_map[idx] {
		case '\n':
			continue
		case '.':
			digitized_map[digit_idx] = 0
			digit_idx++
		case '#':
			digitized_map[digit_idx] = 1
			digit_idx++
		}
	}

	col_count := row_count
	square_count := 0
	//Iterate through all rows
	for row_pos := range row_count {
		//Iterate through cols
		for col_pos := range col_count {
			current_pos := (row_count * row_pos) + col_pos
			max_square_size := 0

			if row_pos > col_pos {
				max_square_size = row_count - row_pos
			} else {
				max_square_size = col_count - col_pos
			}

			for square_size := 2; square_size <= max_square_size; square_size++ {
				if digitized_map[current_pos] == 1 &&
					digitized_map[(square_size-1)+current_pos] == 1 &&
					digitized_map[((square_size-1)*square_size)+(((row_pos+square_size)*col_count)-(square_size*square_size)-(col_count-col_pos-square_size))] == 1 &&
					digitized_map[((square_size*square_size)-1)+(((row_pos+square_size)*col_count)-(square_size*square_size)-(col_count-col_pos-square_size))] == 1 {
					square_count += 1
					fmt.Println("SQUARE FOUND!!!\nCurrent Pos: ", current_pos)
				}
			}
		}
	}

	return square_count
}

func solve_part_1_refactored(train_map string, diag bool) int {
	row_count := 1
	col_count := 0
	cur_col := 0

	for idx := range len(train_map) {
		switch train_map[idx] {
		case '\n':
			row_count += 1
			cur_col = 0
		case '.':
			cur_col += 1
			col_count = max(col_count, cur_col)
		case '#':
			cur_col += 1
			col_count = max(col_count, cur_col)
		}
	}

	digitized_map := make([][]int, row_count)
	for i := range digitized_map {
		digitized_map[i] = make([]int, col_count)
	}
	row_pos := 0
	col_pos := 0
	for idx := range len(train_map) {
		switch train_map[idx] {
		case '\n':
			row_pos += 1
			col_pos = 0
		case '.':
			digitized_map[row_pos][col_pos] = 0
			col_pos += 1
		case '#':
			digitized_map[row_pos][col_pos] = 1
			col_pos += 1
		}
	}

	square_count := 0

	for row_pos := range row_count {
		//Iterate through cols
		for col_pos := range col_count {
			if digitized_map[row_pos][col_pos] == 1 {
				max_square_size := 0
				if row_pos > col_pos {
					max_square_size = row_count - row_pos
				} else {
					max_square_size = col_count - col_pos
				}
				for square_size := 2; square_size <= max_square_size; square_size++ {
					if digitized_map[row_pos][col_pos+square_size-1] == 1 &&
						digitized_map[row_pos+square_size-1][col_pos] == 1 &&
						digitized_map[row_pos+square_size-1][col_pos+square_size-1] == 1 {
						square_count += 1
					}
				}

				if !diag {
					continue
				}

				max_square_size = row_count - 1 - row_pos
				room_right := col_count - 1 - col_pos
				for square_size := 2; square_size <= max_square_size; square_size++ {
					low := max(1, square_size-room_right)
					high := min(square_size-1, col_pos)
					for i := low; i <= high; i++ {
						alt_shift := square_size - i
						// fmt.Println("FiT: ", digitized_map[row_pos][col_pos],
						// 	"ST: ", digitized_map[row_pos+i][col_pos+alt_shift],
						// 	"ThT: ", digitized_map[row_pos+i+alt_shift][col_pos+alt_shift-i],
						// 	"LT: ", digitized_map[row_pos+alt_shift][col_pos-i])
						if digitized_map[row_pos+i][col_pos+alt_shift] == 1 &&
							digitized_map[row_pos+i+alt_shift][col_pos+alt_shift-i] == 1 &&
							digitized_map[row_pos+alt_shift][col_pos-i] == 1 {
							// fmt.Println("FOUND DIAGONAL")
							square_count += 1
						}

					}
				}

			}
		}
	}

	return square_count
}

// func solve_part_2(train_map string) int {

// }

func main() {
	fmt.Println("test")
}
