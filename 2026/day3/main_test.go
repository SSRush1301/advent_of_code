package main

import (
	"testing"
)

const sample_11 = `.....
.....
..#.#
.....
..#.#`

const sample_21 = `.#..#
.....
.....
.#..#
.....`

const sample_31 = `.#.#.
.....
.#.#.
.....
.....`

const sample_41 = `.....
.....
.##..
.##..
.....`

func Test_solve1(t *testing.T) {
	ans := solve_part_1_refactored(sample_11, false)

	if ans != 1 {
		t.Errorf("solve_part_1(sample_11) = %d; want 1", ans)
	}

	ans = solve_part_1_refactored(sample_21, false)

	if ans != 1 {
		t.Errorf("solve_part_1(sample_21) = %d; want 1", ans)
	}

	ans = solve_part_1_refactored(sample_31, false)

	if ans != 1 {
		t.Errorf("solve_part_1(sample_31) = %d; want 1", ans)
	}

	ans = solve_part_1_refactored(sample_41, false)

	if ans != 1 {
		t.Errorf("solve_part_1(sample_41) = %d; want 1", ans)
	}
}

func Test_solve_input1(t *testing.T) {
	ans := solve_part_1_refactored(final_sample_part1, false)

	if ans != 275 {
		t.Errorf("solve_part_2(sample_11) = %d; want 275", ans)
	}
}

// 6
const sample_12 = `#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`

// 6
const sample_22 = `..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`

// 5
const sample_32 = `#.###
.##.#
##.##
.#.#.
.##.#`

func Test_solve_samples_part2(t *testing.T) {
	ans := solve_part_1_refactored(sample_12, true)

	if ans != 6 {
		t.Errorf("solve_part_2(sample_11) = %d; want 6", ans)
	}
}

func Test_solve_input_part2(t *testing.T) {
	ans := solve_part_1_refactored(final_sample_part1, true)

	if ans != 906 {
		t.Errorf("solve_part_2(sample_input) = %d; want 906", ans)
	}
}

const final_sample_part1 = ``
