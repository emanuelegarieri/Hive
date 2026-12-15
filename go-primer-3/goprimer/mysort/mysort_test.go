package mysort

import (
	"math"
	"slices"
	"testing"
)

// Custom type required by the assignment
type ByLength []string

// same same but here
func (x ByLength) Len() int {
	return len(x)
}

// same same but here
func (x ByLength) Less(i, j int) bool {
	return len(x[i]) < len(x[j])
}

// same same but here
func (x ByLength) Swap(i, j int) {
	x[i], x[j] = x[j], x[i]
}

func equalFloat64s(x, y []float64) bool {
	return slices.EqualFunc(x, y, func(a, b float64) bool {
		return a == b || math.IsNaN(a) && math.IsNaN(b)
	})
}

// Test methods of Ints
func TestIntSliceMethods(t *testing.T) {
	x := IntSlice{3, 1, 2}

	if x.Len() != 3 {
		t.Errorf("Len: got %d, want 3", x.Len())
	}

	if !x.Less(1, 0) {
		t.Errorf("Less: expected %d to be less than %d", x[1], x[0])
	}

	x.Swap(0, 1)

	want := IntSlice{1, 3, 2}

	if !slices.Equal(x, want) {
		t.Errorf("Swap: got %v, want %v", x, want)
	}
}

// Test methods of Floats
func TestFloat64SliceMethods(t *testing.T) {
	x := Float64Slice{math.NaN(), 1.5}

	if x.Len() != 2 {
		t.Errorf("Len: got %d, want 2", x.Len())
	}

	if !x.Less(0, 1) {
		t.Errorf("Less: NaN should be less than a non-NaN value")
	}

	if x.Less(1, 0) {
		t.Errorf("Less: a non-NaN value should not be less than NaN")
	}

	x.Swap(0, 1)

	if x[0] != 1.5 || !math.IsNaN(x[1]) {
		t.Errorf("Swap: got %v, want [1.5 NaN]", x)
	}
}

// Ints test
func TestInts(t *testing.T) {
	cases := []struct {
		line  string
		input []int
		want  []int
	}{
		{line: "01", input: nil, want: nil},
		{line: "02", input: []int{}, want: []int{}},
		{line: "03", input: []int{1}, want: []int{1}},
		{line: "04", input: []int{1, 2, 3}, want: []int{1, 2, 3}},
		{line: "05", input: []int{3, 2, 1}, want: []int{1, 2, 3}},
		{line: "06", input: []int{3, 1, 2}, want: []int{1, 2, 3}},
		{line: "07", input: []int{2, 1, 2}, want: []int{1, 2, 2}},
		{line: "08", input: []int{-1, 4, 0, -3}, want: []int{-3, -1, 0, 4}},
	}

	for _, mycase := range cases {
		got := slices.Clone(mycase.input)

		Ints(got)

		if !slices.Equal(got, mycase.want) {
			t.Errorf(
				"line %s: got %v, want %v",
				mycase.line,
				got,
				mycase.want,
			)
		}
	}
}

// Float test
func TestFloat64s(t *testing.T) {
	cases := []struct {
		line  string
		input []float64
		want  []float64
	}{
		{
			line:  "01",
			input: nil,
			want:  nil,
		},
		{
			line:  "02",
			input: []float64{},
			want:  []float64{},
		},
		{
			line:  "03",
			input: []float64{3.2, 1.1, 2.5},
			want:  []float64{1.1, 2.5, 3.2},
		},
		{
			line:  "04",
			input: []float64{-1.5, 4.2, 0, -3.1},
			want:  []float64{-3.1, -1.5, 0, 4.2},
		},
		{
			line: "05",
			input: []float64{
				math.Inf(1),
				0,
				math.NaN(),
				-3.5,
				math.Inf(-1),
			},
			want: []float64{
				math.NaN(),
				math.Inf(-1),
				-3.5,
				0,
				math.Inf(1),
			},
		},
	}

	for _, mycase := range cases {
		got := slices.Clone(mycase.input)

		Float64s(got)

		if !equalFloat64s(got, mycase.want) {
			t.Errorf(
				"line %s: got %v, want %v",
				mycase.line,
				got,
				mycase.want,
			)
		}
	}
}

// String Test
func TestSortByLength(t *testing.T) {
	got := ByLength{"four", "a", "three", "go"}
	want := ByLength{"a", "go", "four", "three"}

	Sort(got)

	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
