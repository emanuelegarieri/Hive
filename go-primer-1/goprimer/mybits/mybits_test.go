package mybits

import (
	"math/bits"
	"testing"
)

func TestOnesCount32(t *testing.T) {
	cases := []uint32{
		0, 1, 3, 5000, 987654321, 2147483648, 4294967295,
	}

	for _, x := range cases {
		got := OnesCount32(x)
		want := bits.OnesCount32(x)
		if got != want {
			t.Errorf("OnesCount32(%032b) = got %d; want %d", x, got, want)
		}
	}
}

func TestLen32(t *testing.T) {
	cases := []uint32{
		0, 1, 3, 5000, 987654321, 2147483648, 4294967295,
	}

	for _, x := range cases {
		got := Len32(x)
		want := bits.Len32(x)
		if got != want {
			t.Errorf("Len32(%032b) = got %d; want %d", x, got, want)
		}
	}
}

func TestRotateLeft32(t *testing.T) {
	cases := []struct {
		x uint32
		k int
	}{
		{x: 0, k: 0},
		{x: 1, k: 1},
		{x: 3, k: 31},
		{x: 5000, k: 32},
		{x: 987654321, k: 33},
		{x: 2147483648, k: -1},
		{x: 4294967295, k: -33},
	}

	for _, pair := range cases {
		got := RotateLeft32(pair.x, pair.k)
		want := bits.RotateLeft32(pair.x, pair.k)
		if got != want {
			t.Errorf("RotateLeft32(%032b, %d) = got %032b; want %032b", pair.x, pair.k, got, want)
		}
	}
}

func TestReverse32(t *testing.T) {
	cases := []uint32{
		0, 1, 3, 5000, 987654321, 2147483648, 4294967295,
	}

	for _, x := range cases {
		got := Reverse32(x)
		want := bits.Reverse32(x)
		if got != want {
			t.Errorf("Reverse32(%032b) = got %032b; want %032b", x, got, want)
		}
	}
}

func TestReverseBytes32(t *testing.T) {
	cases := []uint32{
		0, 1, 3, 5000, 987654321, 2147483648, 4294967295,
	}

	for _, x := range cases {
		got := ReverseBytes32(x)
		want := bits.ReverseBytes32(x)
		if got != want {
			t.Errorf("ReverseBytes32(%032b) = got %032b; want %032b", x, got, want)
		}
	}
}
