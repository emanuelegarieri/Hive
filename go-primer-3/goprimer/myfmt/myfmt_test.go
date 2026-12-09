package myfmt

import (
	"errors"
	"testing"
)

func TestSprint(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	minInt := -maxInt - 1
	type Name string

	cases := []struct {
		line  string
		input any
		want  string
	}{
		{line: "01", input: nil, want: "<nil>"},
		{line: "02", input: "Ciao", want: "Ciao"},
		{line: "03", input: true, want: "true"},
		{line: "04", input: false, want: "false"},
		{line: "05", input: int(0), want: "0"},
		{line: "06", input: int(123), want: "123"},
		{line: "07", input: int(-2147483648), want: "-2147483648"},
		{line: "08", input: maxInt, want: "9223372036854775807"},
		{line: "09", input: minInt, want: "-9223372036854775808"},
		{line: "10", input: int64(-9223372036854775808), want: "-9223372036854775808"},
		{line: "11", input: int64(9223372036854775807), want: "9223372036854775807"},
		{line: "12", input: uint64(18446744073709551615), want: "18446744073709551615"},
		{line: "13", input: []byte{'a', 'b', 'c'}, want: "abc"},
		{line: "14", input: errors.New("boom"), want: "boom"},
		{line: "15", input: float64(3.14), want: "%!(unsupported type)"},
		{line: "16", input: Name("Ciao"), want: "%!(unsupported type)"},
		{line: "16", input: []int{1, 2, 3}, want: "%!(unsupported type)"},
	}

	for _, mycase := range cases {
		got := Sprint(mycase.input)

		if got != mycase.want {
			t.Errorf("line %s: got %q, want %q", mycase.line, got, mycase.want)
		}
	}
}
