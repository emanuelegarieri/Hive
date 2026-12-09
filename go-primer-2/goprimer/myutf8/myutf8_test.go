package myutf8

import (
	"testing"
	"unicode/utf8"
)

func TestValidRune(t *testing.T) {
	cases := []rune{-1, 0, 'a', 'b', 0x7F, 0x80, 'é', 0x7FF, 0x800, '日', 0xD7FF, 0xD800, 0xDFFF, 0xE000, 0xFFFF, 0x10000, '😀', 0x10FFFF, 0x110000}

	for _, x := range cases {
		got := ValidRune(x)
		want := utf8.ValidRune(x)
		if got != want {
			t.Errorf("ValidRune Error: Got: %t, Want: %t, Value was: %c", got, want, x)
		}
	}
}

func TestRuneLen(t *testing.T) {
	cases := []rune{-1, 0, 'a', 'b', 0x7F, 0x80, 'é', 0x7FF, 0x800, '日', 0xD7FF, 0xD800, 0xDFFF, 0xE000, 0xFFFF, 0x10000, '😀', 0x10FFFF, 0x110000}

	for _, x := range cases {
		got := RuneLen(x)
		want := utf8.RuneLen(x)
		if got != want {
			t.Errorf("RuneLen Error: Got: %d, Want: %d, Value was: %c", got, want, x)
		}
	}
}

func TestEncodeRune(t *testing.T) {
	var got int
	var want int
	var check_g bool
	var check_w bool
	for n := range 5 {
		buf := make([]byte, n)
		cases := []rune{-1, 0, 'a', 'b', 0x7F, 0x80, 'é', 0x7FF, 0x800, '日', 0xD7FF, 0xD800, 0xDFFF, 0xE000, 0xFFFF, 0x10000, '😀', 0x10FFFF, 0x110000}

		for _, x := range cases {
			check_w = true
			got, check_g = EncodeRune(buf, x)

			func() {
				defer func() {
					if recover() != nil {
						check_w = false
						want = 0
					}
				}()
				want = utf8.EncodeRune(buf, x)
			}()

			if got != want || check_g != check_w {
				t.Errorf("EncodeRune Error: Got: %d, Want: %d || Check Got: %t, Check Want: %t|| Parameters(%d, %c)", got, want, check_g, check_w, buf, x)
			}
		}
	}
}

func TestAppendRune(t *testing.T) {
	cases := []struct {
		x []byte
		y rune
	}{
		{x: nil, y: -1},
		{x: []byte{}, y: 0},

		{x: make([]byte, 0, 1), y: 'a'},
		{x: make([]byte, 0, 2), y: 0x7F},
		{x: make([]byte, 0, 3), y: 0x80},
		{x: make([]byte, 0, 4), y: '😀'},
		{x: make([]byte, 0, 32), y: 0x10FFFF},

		{x: []byte{0x00}, y: 0},
		{x: []byte{0x7F}, y: 1},
		{x: []byte{0x80}, y: 'a'},
		{x: []byte{0xFF}, y: 'é'},

		{x: []byte{0x00, 0xFF}, y: 0x7F},
		{x: []byte{0xAA, 0xBB}, y: 0x80},
		{x: []byte{0xC0, 0xAF}, y: 0x7FF},
		{x: []byte{0xFE, 0xFF}, y: 0x800},

		{x: []byte{0x61, 0x62, 0x63}, y: '日'},
		{x: []byte{0xC3, 0xA9}, y: '😀'},
		{x: []byte{0xE2, 0x82, 0xAC}, y: 0xD7FF},
		{x: []byte{0xF0, 0x9F, 0x98, 0x80}, y: 0xE000},

		{x: []byte{0xC2}, y: 0x80},
		{x: []byte{0xE2, 0x82}, y: 0x800},
		{x: []byte{0xF0, 0x9F, 0x98}, y: 0x10000},
		{x: []byte{0x80, 0x80, 0x80}, y: 0x10FFFF},

		{x: append(make([]byte, 0, 4), 0x11), y: 'a'},
		{x: append(make([]byte, 0, 4), 0x11, 0x22), y: 'é'},
		{x: append(make([]byte, 0, 4), 0x11, 0x22, 0x33), y: '日'},
		{x: append(make([]byte, 0, 4), 0x11, 0x22, 0x33, 0x44), y: '😀'},

		{x: []byte{0xDE, 0xAD, 0xBE, 0xEF}, y: 0xD800},
		{x: []byte{0x12, 0x34, 0x56, 0x78}, y: 0xDFFF},
		{x: []byte{0xFF, 0xFE, 0xFD, 0xFC}, y: 0x110000},
		{x: []byte{0x00, 0x01, 0x02, 0x03}, y: -2},

		{x: []byte{
			0x00, 0x11, 0x22, 0x33,
			0x44, 0x55, 0x66, 0x77,
			0x88, 0x99, 0xAA, 0xBB,
			0xCC, 0xDD, 0xEE, 0xFF,
		}, y: 'A'},

		{x: []byte{
			0xFF, 0x00, 0x80, 0x7F,
			0xC0, 0xAF, 0xED, 0xA0,
			0x80, 0xF5, 0xFE, 0xFF,
			0x10, 0x20, 0x30, 0x40,
			0x50, 0x60, 0x70, 0x80,
			0x90, 0xA0, 0xB0, 0xC0,
			0xD0, 0xE0, 0xF0, 0xFF,
		}, y: 0x7FF},

		{x: []byte("prefisso ASCII abbastanza lungo"), y: '€'},
		{x: []byte("test con UTF-8: è già dentro 😀"), y: '界'},

		{x: []byte{0x01, 0x02, 0x03}, y: 0xFFFD},
		{x: []byte{0x10, 0x20, 0x30}, y: 0xFFFF},
		{x: []byte{0x40, 0x50, 0x60}, y: 0x10000},
		{x: []byte{0x70, 0x80, 0x90}, y: 0x10FFFF},

		{x: []byte{0xA1}, y: -0x80000000},
		{x: []byte{0xB2}, y: 0x7FFFFFFF},
	}
	for _, pair := range cases {
		to_mine := make([]byte, len(pair.x), cap(pair.x))
		to_standard := make([]byte, len(pair.x), cap(pair.x))
		copy(to_mine, pair.x)
		copy(to_standard, pair.x)
		got := AppendRune(to_mine, pair.y)
		want := utf8.AppendRune(to_standard, pair.y)
		if len(got) != len(want) {
			t.Errorf("AppendRune Error: Got: %x, Want: %x, Value was: %c anc %c", got, want, pair.x, pair.y)
			continue
		}
		for p := range got {
			if got[p] != want[p] {
				t.Errorf("AppendRune Error: Got: %x, Want: %x, Value was: %x and %x", got, want, pair.x, pair.y)
			}
		}
	}
}
