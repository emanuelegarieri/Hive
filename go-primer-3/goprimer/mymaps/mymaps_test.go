package mymaps

import (
	"testing"
)

func TestEqual(t *testing.T) {
	cases := []struct {
		line string
		x    map[string]int
		y    map[string]int
		want bool
	}{
		{line: "01", x: map[string]int{"One": 1}, y: map[string]int{"One": 1}, want: true},
		{line: "02", x: map[string]int{"Two": 2}, y: map[string]int{"One": 1}, want: false},
		{line: "03", x: map[string]int{"Two": 2}, y: map[string]int{"One": 2}, want: false},
		{line: "04", x: map[string]int{"One": 1, "Two": 2}, y: map[string]int{"One": 1, "Two": 2}, want: true},
		{line: "05", x: map[string]int{"One": 1, "Two": 1}, y: map[string]int{"One": 1, "Two": 2}, want: false},
		{line: "06", x: map[string]int{"One": 1, "Two": 2}, y: map[string]int{"One": 1, "Two": 1}, want: false},
		{line: "07", x: map[string]int{"One": 1, "Two": 2}, y: map[string]int{"One": 1}, want: false},
		{line: "08", x: map[string]int{}, y: map[string]int{"One": 1}, want: false},
		{line: "09", x: map[string]int{}, y: map[string]int{}, want: true},
		{line: "10", x: nil, y: map[string]int{}, want: true},
		{line: "11", x: nil, y: nil, want: true},
		{line: "12", x: map[string]int{}, y: nil, want: true},
	}

	for _, mycase := range cases {
		got := Equal(mycase.x, mycase.y)
		if mycase.want != got {
			t.Errorf("Error on line: %v", mycase.line)
		}
	}
}

func TestClone(t *testing.T) {
	cases := []struct {
		line string
		x    map[string]int
		want map[string]int
	}{
		{line: "01", x: map[string]int{"One": 1}, want: map[string]int{"One": 1}},
		{line: "02", x: map[string]int{"Two": 2}, want: map[string]int{"Two": 2}},
		{line: "03", x: map[string]int{"One": 1, "Two": 2}, want: map[string]int{"One": 1, "Two": 2}},
		{line: "04", x: map[string]int{}, want: map[string]int{}},
		{line: "05", x: nil, want: nil},
	}

	for _, mycase := range cases {
		got := Clone(mycase.x)
		if !Equal(mycase.want, got) {
			t.Errorf("Error on line: %v", mycase.line)
		}
	}
}

func TestClear(t *testing.T) {
	cases := []struct {
		line string
		x    map[string]int

		want map[string]int
	}{
		{line: "01", x: map[string]int{"One": 1}, want: map[string]int{}},
		{line: "02", x: map[string]int{"Two": 2}, want: map[string]int{}},
		{line: "03", x: map[string]int{"One": 1, "Two": 2}, want: map[string]int{}},
		{line: "04", x: map[string]int{}, want: map[string]int{}},
		{line: "05", x: nil, want: nil},
	}

	for _, mycase := range cases {
		Clear(mycase.x)
		if !Equal(mycase.x, mycase.want) {
			t.Errorf("Error on line: %v", mycase.line)
		}
	}
}
