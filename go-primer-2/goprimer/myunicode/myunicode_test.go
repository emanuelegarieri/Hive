package myunicode

import (
	"testing"
	"unicode"
)

func TestIsDigit(t *testing.T) {
	for x := range 127 {
		got := IsDigit(rune(x))
		want := unicode.IsDigit(rune(x))
		if got != want {
			t.Errorf("IsDigit - Got: %v, Want: %v, on: %c, %v", got, want, x, x)
		}
	}
}

func TestIsLetter(t *testing.T) {
	for x := range 127 {
		got := IsLetter(rune(x))
		want := unicode.IsLetter(rune(x))
		if got != want {
			t.Errorf("IsLetter - Got: %v, Want: %v, on: %c, %v", got, want, x, x)
		}
	}
}

func TestIsSpace(t *testing.T) {
	for x := range 127 {
		got := IsSpace(rune(x))
		want := unicode.IsSpace(rune(x))
		if got != want {
			t.Errorf("IsSpace - Got: %v, Want: %v, on: %c, %v", got, want, x, x)
		}
	}
}

func TestIsUpper(t *testing.T) {
	for x := range 127 {
		got := IsUpper(rune(x))
		want := unicode.IsUpper(rune(x))
		if got != want {
			t.Errorf("IsUpper - Got: %v, Want: %v, on: %c, %v", got, want, x, x)
		}
	}
}

func TestIsLower(t *testing.T) {
	for x := range 127 {
		got := IsLower(rune(x))
		want := unicode.IsLower(rune(x))
		if got != want {
			t.Errorf("IsLower - Got: %v, Want: %v, on: %c, %v", got, want, x, x)
		}
	}
}

func TestIsPunct(t *testing.T) {
	for x := range 127 {
		got := IsPunct(rune(x))
		want := unicode.IsPunct(rune(x))
		if got != want {
			t.Errorf("IsPunct - Got: %v, Want: %v, on: %c, %v", got, want, x, x)
		}
	}
}

func TestIsControl(t *testing.T) {
	for x := range 127 {
		got := IsControl(rune(x))
		want := unicode.IsControl(rune(x))
		if got != want {
			t.Errorf("IsControl - Got: %v, Want: %v, on: %c, %v", got, want, x, x)
		}
	}
}

func TestToUpper(t *testing.T) {
	for x := range 127 {
		got := ToUpper(rune(x))
		want := unicode.ToUpper(rune(x))
		if got != want {
			t.Errorf("ToUpper - Got: %v, Want: %v, on: %c, %v", got, want, x, x)
		}
	}
}

func TestToLower(t *testing.T) {
	for x := range 127 {
		got := ToLower(rune(x))
		want := unicode.ToLower(rune(x))
		if got != want {
			t.Errorf("ToLower - Got: %v, Want: %v, on: %c, %v", got, want, x, x)
		}
	}
}
