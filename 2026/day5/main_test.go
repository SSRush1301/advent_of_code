package main

import "testing"

const sample_1 = `[9] [*9] [/2] [1->9] [oct] [bksp]`
const sample_2 = `[1->9] [oct] [*9] [3] [0->9] [bksp] [/2] [*8] [7]`

// 121
const subsample_1 = `[9][*9][oct]`

// 5
const subsample_2 = `[9][oct][/2]`

// 143
const subsample_3 = `[9][9][oct]`

func Test_solve_sample(t *testing.T) {
	ans := solve_part_1(sample_1)

	if ans != 4268 {
		t.Errorf("Expected: 4268, Got: %d", ans)
	}
}

func Test_solve_input(t *testing.T) {
	ans := solve_part_1(sample_2)

	if ans != 4268 {
		t.Errorf("Expected: 4268, Got: %d", ans)
	}
}

func Test_solve_calculation(t *testing.T) {
	ops, _ := getOpsConversions(subsample_1)
	ans := calculate_program(ops)

	if ans != 121 {
		t.Errorf("Expected 121, Got: %d", ans)
	}

	ops, _ = getOpsConversions(subsample_2)
	ans = calculate_program(ops)

	if ans != 5 {
		t.Errorf("Expected 121, Got: %d", ans)
	}

	ops, _ = getOpsConversions(subsample_3)
	ans = calculate_program(ops)

	if ans != 143 {
		t.Errorf("Expected 121, Got: %d", ans)
	}
}
