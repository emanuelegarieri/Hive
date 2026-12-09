package mystrconv

import (
	"strconv"
	"testing"
)

func TestFormatUint(t *testing.T) {
	cases := []struct {
		x uint64
		y int
	}{
		{x: 0, y: 2},
		{x: 0, y: 10},
		{x: 1, y: 2},
		{x: 2, y: 2},
		{x: 15, y: 16},
		{x: 16, y: 16},
		{x: 35, y: 36},
		{x: 36, y: 36},
		{x: 255, y: 2},
		{x: 255, y: 8},
		{x: 255, y: 10},
		{x: 255, y: 16},
		{x: 255, y: 36},
		{x: 987654321, y: 10},
		{x: 18446744073709551615, y: 2},
		{x: 18446744073709551615, y: 10},
		{x: 18446744073709551615, y: 16},
		{x: 18446744073709551615, y: 36},
		{x: 42, y: -1},
		{x: 42, y: 0},
		{x: 42, y: 1},
		{x: 42, y: 37},
	}

	var check_want bool = true
	var check_got bool
	var got string
	var want string

	for _, p := range cases {
		check_want = true
		got, check_got = FormatUint(p.x, p.y)

		func() {
			defer func() {
				if recover() != nil {
					check_want = false
					want = ""
				}
			}()
			want = strconv.FormatUint(p.x, p.y)
		}()

		if got != want || check_got != check_want {
			t.Errorf("FormatUint(%v, %v) = got: %s; want: %s; check_got: %t; check_want: %t", p.x, p.y, got, want, check_got, check_want)
		}
	}
}

func TestFormatInt(t *testing.T) {
	cases := []struct {
		x int64
		y int
	}{
		{x: 0, y: 2},
		{x: 0, y: 10},
		{x: -1, y: 2},
		{x: 2, y: 2},
		{x: 15, y: 16},
		{x: 16, y: 16},
		{x: -35, y: 36},
		{x: 36, y: 36},
		{x: 255, y: 2},
		{x: -255, y: 8},
		{x: 255, y: 10},
		{x: -255, y: 16},
		{x: 255, y: 36},
		{x: 987654321, y: 10},
		{x: 9223372036854775807, y: 2},
		{x: -9223372036854775807, y: 10},
		{x: 9223372036854775807, y: 16},
		{x: 9223372036854775807, y: 36},
		{x: 42, y: -1},
		{x: -42, y: 0},
		{x: -42, y: 1},
		{x: 42, y: 37},
		{x: -42, y: 37},
	}

	var check_want bool = true
	var check_got bool
	var got string
	var want string

	for _, p := range cases {
		check_want = true
		got, check_got = FormatInt(p.x, p.y)

		func() {
			defer func() {
				if recover() != nil {
					check_want = false
					want = ""
				}
			}()
			want = strconv.FormatInt(p.x, p.y)
		}()

		if got != want || check_got != check_want {
			t.Errorf("FormatInt(%v, %v) = got: %s; want: %s; check_got: %t; check_want: %t", p.x, p.y, got, want, check_got, check_want)
		}
	}
}

func TestParseUint(t *testing.T) {
	cases := []struct {
		x string
		y int
		z int
	}{
		{x: "0", y: 2, z: 0},
		{x: "0", y: 10, z: 0},
		{x: "-1", y: 2, z: 1},
		{x: "2", y: 2, z: 2},
		{x: "15", y: 16, z: 2},
		{x: "16", y: 16, z: 8},
		{x: "-35", y: 36, z: 8},
		{x: "36", y: 36, z: 8},
		{x: "255", y: 2, z: 8},
		{x: "-255", y: 8, z: 30},
		{x: "255", y: 10, z: 30},
		{x: "-255", y: 16, z: 30},
		{x: "255", y: 36, z: 36},
		{x: "987654321", y: 10},
		{x: "9223372036854775807", y: 2, z: 8},
		{x: "-9223372036854775807", y: 10, z: 16},
		{x: "9223372036854775807", y: 16, z: 32},
		{x: "9223372036854775807", y: 36, z: 64},
		{x: "18446744073709551615", y: 2, z: 36},
		{x: "-18446744073709551615", y: 10, z: 36},
		{x: "18446744073709551615", y: 16, z: 36},
		{x: "18446744073709551615", y: 36, z: 64},
		{x: "42", y: -1, z: 64},
		{x: "-42", y: 0, z: 64},
		{x: "-42", y: 1, z: 64},
		{x: "42", y: 37, z: 64},
		{x: "-42", y: 37, z: 64},
	}

	var check_want bool = true

	for _, p := range cases {
		check_want = true
		got, check_got := ParseUint(p.x, p.y, p.z)
		want, err := strconv.ParseUint(p.x, p.y, p.z)
		if err != nil {
			check_want = false
			want = 0
		}
		if got != want || check_got != check_want {
			t.Errorf("ParseUint(%v, %v, %v) = got: %v; want: %v; check_got: %t; check_want: %t", p.x, p.y, p.z, got, want, check_got, check_want)
		}
	}
}

func TestAtoi(t *testing.T) {
	cases := []string{
		"",
		"0",
		"+0",
		"-0",
		"1",
		"-1",
		"42",
		"+42",
		"-42",
		"00042",
		"-00042",
		"987654321",
		"9223372036854775807",
		"-9223372036854775808",
		"9223372036854775808",
		"-9223372036854775809",
		"18446744073709551615",
		"18446744073709551616",
		"+",
		"-",
		"++42",
		"--42",
		"+-42",
		"-+42",
		"4.2",
		"4a",
		"a4",
		" 42",
		"42 ",
		"4 2",
		"0x2a",
		"1_000",
		"1 2",
	}

	var check_want bool = true
	for _, x := range cases {
		check_want = true
		got, check_got := Atoi(x)
		want, err := strconv.Atoi(x)
		if err != nil {
			check_want = false
			want = 0
		}
		if got != want || check_got != check_want {
			t.Errorf("Atoi(%v) = got: %v; want: %v; check_got: %t; check_want: %t", x, got, want, check_got, check_want)
		}
	}
}
