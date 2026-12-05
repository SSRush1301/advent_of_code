package main

import "testing"

// ovyvo
const sample_1 = `o??v???y`

// bvbg
const sample_2 = `??bg?v??`

// bbv
const sample_4 = `???b?v??`

// b
const sample_3 = `??b?????`

func Test_part_1(t *testing.T) {

	ans := get_instruction_count(sample_1)
	if 5 != ans {
		t.Errorf("Expected: 5, Got: %d", ans)
	}

	ans = get_instruction_count(sample_2)
	if 4 != ans {
		t.Errorf("Expected 4, Got: %d", ans)
	}

	ans = get_instruction_count(sample_3)
	if 1 != ans {
		t.Errorf("Expected 1, Got %d", ans)
	}
}
