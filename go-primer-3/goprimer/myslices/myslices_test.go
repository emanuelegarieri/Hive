package myslices

import (
	"slices"
	"testing"
)

func TestIntsEqual(t *testing.T) {
	cases := []struct {
		line string
		x    []int
		y    []int
	}{
		{line: "01", x: []int{}, y: []int{}},
		{line: "02", x: []int{1, 2, 3}, y: []int{}},
		{line: "03", x: []int{}, y: []int{1, 2, 3}},
		{line: "04", x: []int{1, 2, 3}, y: []int{1, 2, 3}},
		{line: "05", x: []int{1, 2, 3}, y: []int{4, 5, 6}},
		{line: "06", x: []int{1, 2, 3}, y: []int{1}},
		{line: "07", x: []int{1}, y: []int{1, 2, 3}},
		{line: "08", x: []int{1, 2, 3}, y: []int{1, 2}},
		{line: "09", x: []int{1, 2}, y: []int{1, 2, 3}},
		{line: "10", x: []int{2147483648}, y: []int{1, 2, 3}},
		{line: "11", x: []int{1, 2, 3}, y: []int{2147483648}},
		{line: "12", x: []int{2147483648}, y: []int{2147483648}},
	}

	for _, mycase := range cases {
		want := slices.Equal(mycase.x, mycase.y)
		got := IntsEqual(mycase.x, mycase.y)
		if want != got {
			t.Errorf("Error on line: %v", mycase.line)
		}
	}
}

func TestIntsClone(t *testing.T) {
	cases := []struct {
		line string
		x    []int
		y    []int
	}{
		{line: "01", x: []int{}},
		{line: "02", x: []int{1, 2, 3}},
		{line: "03", x: []int{}},
		{line: "04", x: []int{1, 2, 3}},
		{line: "05", x: []int{1, 2, 3}},
		{line: "06", x: []int{1, 2, 3}},
		{line: "07", x: []int{1}},
		{line: "08", x: []int{1, 2, 3}},
		{line: "09", x: []int{1, 2}},
		{line: "10", x: []int{2147483648}},
		{line: "11", x: []int{1, 2, 3}},
		{line: "12", x: []int{2147483648}},
	}

	for _, mycase := range cases {
		want := slices.Clone(mycase.x)
		got := IntsClone(mycase.x)
		if len(want) != len(got) {
			t.Errorf("Error on line: %v", mycase.line)
		}
		for i := range mycase.x {
			if want[i] != got[i] {
				t.Errorf("Error on line: %v", mycase.line)
			}
		}
	}
}

func TestIntsInsert(t *testing.T) {
	var want []int
	var got []int
	var check_w bool
	var check_g bool

	cases := []struct {
		line string
		x    []int
		y    []int
		z    int
	}{
		{line: "01", x: []int{}, y: []int{}, z: 5},
		{line: "02", x: []int{1, 2, 3}, y: []int{}, z: 0},
		{line: "03", x: []int{}, y: []int{1, 2, 3}, z: 0},
		{line: "04", x: []int{1, 2, 3}, y: []int{1, 2, 3}, z: 1},
		{line: "05", x: []int{1, 2, 3}, y: []int{4, 5, 6}, z: 3},
		{line: "06", x: []int{1, 2, 3}, y: []int{1}, z: 2},
		{line: "07", x: []int{1}, y: []int{1, 2, 3}, z: 8},
		{line: "08", x: []int{1, 2, 3}, y: []int{1, 2}, z: 1},
		{line: "09", x: []int{1, 2}, y: []int{1, 2, 3}, z: 2},
		{line: "10", x: []int{2147483648}, y: []int{1, 2, 3}, z: 0},
		{line: "11", x: []int{1, 2, 3}, y: []int{2147483648}, z: 1},
		{line: "12", x: []int{2147483648}, y: []int{2147483648}, z: 0},
	}
	for _, mycase := range cases {
		check_w = true
		got, check_g = IntsInsert(mycase.x, mycase.z, mycase.y)

		func() {
			defer func() {
				if recover() != nil {
					check_w = false
					want = nil
				}
			}()
			want = slices.Insert(slices.Clone(mycase.x), mycase.z, mycase.y...)
		}()

		if !slices.Equal(want, got) || check_w != check_g {
			t.Errorf("Error on line: %v", mycase.line)
		}
	}
}

func TestIntsMax(t *testing.T) {
	var want int
	var got int
	var check_w bool
	var check_g bool

	cases := []struct {
		line string
		x    []int
		y    []int
	}{
		{line: "01", x: []int{}},
		{line: "02", x: []int{1, 2, 3}},
		{line: "03", x: []int{}},
		{line: "04", x: []int{1, 2, 3}},
		{line: "05", x: []int{1, 2, 3}},
		{line: "06", x: []int{1, 2, 3}},
		{line: "07", x: []int{1}},
		{line: "08", x: []int{1, 2, 3}},
		{line: "09", x: []int{1, 2}},
		{line: "10", x: []int{2147483648}},
		{line: "11", x: []int{1, 2, 3}},
		{line: "12", x: []int{2147483648}},
	}

	for _, mycase := range cases {
		check_w = true
		got, check_g = IntsMax(mycase.x)

		func() {
			defer func() {
				if recover() != nil {
					check_w = false
					want = 0
				}
			}()
			want = slices.Max(slices.Clone(mycase.x))
		}()

		if want != got || check_w != check_g {
			t.Errorf("Error on line: %v", mycase.line)
		}
	}
}

func TestIntsDeleteFunc(t *testing.T) {
	cases := []struct {
		line string
		x    []int
		y    func(int) bool
	}{
		{line: "01", x: []int{1, 2, 3, 4}, y: func(i int) bool { return i%2 == 0 }},
		{line: "02", x: []int{1, 2, 3, 0}, y: func(i int) bool { return i%2 == 0 }},
		{line: "03", x: []int{}, y: func(i int) bool { return i%2 == 0 }},
		{line: "04", x: []int{1, 3}, y: func(i int) bool { return i%2 == 0 }},
		{line: "05", x: []int{1}, y: func(i int) bool { return i%2 == 0 }},
		{line: "06", x: []int{2}, y: func(i int) bool { return i%2 == 0 }},
		{line: "07", x: []int{1, 2}, y: func(i int) bool { return i%2 == 0 }},
		{line: "08", x: []int{2, 4, 6, 8}, y: func(i int) bool { return i%2 == 0 }},
		{line: "09", x: []int{2147483648}, y: func(i int) bool { return i%2 == 0 }},
	}

	for _, mycase := range cases {
		want := slices.DeleteFunc(mycase.x, mycase.y)
		got := IntsDeleteFunc(mycase.x, mycase.y)
		if !slices.Equal(want, got) {
			t.Errorf("Error on line: %v", mycase.line)
		}
	}
}

func TestIntsFilter(t *testing.T) {
	cases := []struct {
		line string
		x    []int
		y    func(int) bool
		z    []int
	}{
		{line: "01", x: []int{1, 2, 3, 4}, y: isEqual, z: []int{2, 4}},
		{line: "02", x: []int{1, 2, 3, 0}, y: isEqual, z: []int{2, 0}},
		{line: "03", x: []int{}, y: isEqual, z: []int{}},
		{line: "04", x: []int{1, 3}, y: isEqual, z: []int{}},
		{line: "05", x: []int{1}, y: isEqual, z: []int{}},
		{line: "06", x: []int{2}, y: isEqual, z: []int{2}},
		{line: "07", x: []int{1, 2}, y: isEqual, z: []int{2}},
		{line: "08", x: []int{2, 4, 6, 8}, y: isEqual, z: []int{2, 4, 6, 8}},
		{line: "09", x: []int{2147483648}, y: isEqual, z: []int{2147483648}},
	}

	for _, mycase := range cases {
		want := mycase.z
		got := IntsFilter(mycase.x, mycase.y)
		if !slices.Equal(want, got) {
			t.Errorf("Error on line: %v", mycase.line)
		}
	}
}

func TestIntsMap(t *testing.T) {
	cases := []struct {
		line string
		x    []int
		y    func(int) int
		z    []int
	}{
		{line: "01", x: []int{1, 2, 3, 4}, y: double, z: []int{2, 4, 6, 8}},
		{line: "02", x: []int{1, 2, 3, 0}, y: double, z: []int{2, 4, 6, 0}},
		{line: "03", x: []int{}, y: double, z: []int{}},
		{line: "04", x: []int{1, 3}, y: double, z: []int{2, 6}},
		{line: "05", x: []int{1}, y: double, z: []int{2}},
		{line: "06", x: []int{2}, y: double, z: []int{4}},
		{line: "07", x: []int{1, 2}, y: double, z: []int{2, 4}},
		{line: "08", x: []int{2, 4, 6, 8}, y: double, z: []int{4, 8, 12, 16}},
		{line: "09", x: []int{2147483648}, y: double, z: []int{4294967296}},
	}

	for _, mycase := range cases {
		want := mycase.z
		got := IntsMap(mycase.x, mycase.y)
		if !slices.Equal(want, got) {
			t.Errorf("Error on line: %v", mycase.line)
		}
	}
}
