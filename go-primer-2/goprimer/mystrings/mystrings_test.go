package mystrings

import (
	"strings"
	"testing"
)

func TestIndex(t *testing.T) {
	cases := []struct {
		x string
		y string
	}{
		{x: "somethingverylongwithsomerepetitionwithsomerepetition", y: "some"},
		{x: "somethingverylongwithsomerepetitionwithsomerepetition", y: "casa"},
		{x: "somethingverylongwithsomerepetitionwithsomerepetition", y: "SOME"},
		{x: "somethingverylongwithsomerepetitionwithsomerepetition", y: "wITH"},
		{x: "", y: ""},
		{x: "with", y: ""},
		{x: "caffè", y: "è"},
		{x: "ciao", y: "oltre"},
		{x: "", y: "a"},         // stringa vuota, ricerca non vuota
		{x: "with", y: "with"},  // uguaglianza completa
		{x: "abcde", y: "de"},   // match nell’ultima posizione possibile
		{x: "aaaaa", y: "aaa"},  // sovrapposizioni
		{x: "aaaa", y: "aaab"},  // stesso inizio, poi fallisce
		{x: "caffè", y: "ffè"},  // ASCII + runa multibyte
		{x: "a😀b", y: "😀"},      // indice atteso 1
		{x: "😀ciao", y: "ciao"}, // indice atteso 4, non 1
	}

	for _, pair := range cases {
		want := strings.Index(pair.x, pair.y)
		got := Index(pair.x, pair.y)
		if want != got {
			t.Errorf("Index Error || Got: %d, Want: %d || Substring: %v", got, want, pair.y)
		}
	}
}

func TestHasPrefix(t *testing.T) {
	cases := []struct {
		x string
		y string
	}{
		{x: "somethingverylongwithsomerepetitionwithsomerepetition", y: "some"},
		{x: "somethingverylongwithsomerepetitionwithsomerepetition", y: "casa"},
		{x: "somethingverylongwithsomerepetitionwithsomerepetition", y: "SOME"},
		{x: "somethingverylongwithsomerepetitionwithsomerepetition", y: "wITH"},
		{x: "", y: ""},
		{x: "with", y: ""},
		{x: "caffè", y: "è"},
		{x: "ciao", y: "oltre"},
		{x: "", y: "a"},         // stringa vuota, ricerca non vuota
		{x: "with", y: "with"},  // uguaglianza completa
		{x: "abcde", y: "de"},   // match nell’ultima posizione possibile
		{x: "aaaaa", y: "aaa"},  // sovrapposizioni
		{x: "aaaa", y: "aaab"},  // stesso inizio, poi fallisce
		{x: "caffè", y: "ffè"},  // ASCII + runa multibyte
		{x: "a😀b", y: "😀"},      // indice atteso 1
		{x: "😀ciao", y: "ciao"}, // indice atteso 4, non 1
	}

	for _, pair := range cases {
		want := strings.HasPrefix(pair.x, pair.y)
		got := HasPrefix(pair.x, pair.y)
		if want != got {
			t.Errorf("HasPrefix Error || Got: %t, Want: %t || Substring: %v", got, want, pair.y)
		}
	}
}

func TestCut(t *testing.T) {
	cases := []struct {
		x string
		y string
	}{
		{x: "somethingverylongwithsomerepetitionwithsomerepetition", y: "some"},
		{x: "somethingverylongwithsomerepetitionwithsomerepetition", y: "casa"},
		{x: "somethingverylongwithsomerepetitionwithsomerepetition", y: "SOME"},
		{x: "somethingverylongwithsomerepetitionwithsomerepetition", y: "wITH"},
		{x: "", y: ""},
		{x: "with", y: ""},
		{x: "caffè", y: "è"},
		{x: "ciao", y: "oltre"},
		{x: "", y: "a"},         // stringa vuota, ricerca non vuota
		{x: "with", y: "with"},  // uguaglianza completa
		{x: "abcde", y: "de"},   // match nell’ultima posizione possibile
		{x: "aaaaa", y: "aaa"},  // sovrapposizioni
		{x: "aaaa", y: "aaab"},  // stesso inizio, poi fallisce
		{x: "caffè", y: "ffè"},  // ASCII + runa multibyte
		{x: "a😀b", y: "😀"},      // indice atteso 1
		{x: "😀ciao", y: "ciao"}, // indice atteso 4, non 1
	}

	for _, pair := range cases {
		want_b, want_a, want_c := strings.Cut(pair.x, pair.y)
		got_b, got_a, got_c  := Cut(pair.x, pair.y)
		if want_b != got_b  || want_a != got_a || want_c != got_c {
			t.Errorf("Cut Error || Got Before: %v, Want Before: %v || Got After: %v, Want After: %v || Got Check: %t, Want Check: %t || Substring: %v", got_b, want_b, got_a, want_a, got_c, want_c, pair.y)
		}
	}
}

func TestCount(t *testing.T) {
	cases := []struct {
		n string
		x string
		y string
	}{
		{n: "01", x: "somethingverylongwithsomerepetitionwithsomerepetition", y: "some"},
		{n: "02", x: "somethingverylongwithsomerepetitionwithsomerepetition", y: "casa"},
		{n: "03", x: "somethingverylongwithsomerepetitionwithsomerepetition", y: "SOME"},
		{n: "04", x: "somethingverylongwithsomerepetitionwithsomerepetition", y: "wITH"},
		{n: "05", x: "", y: ""},
		{n: "06", x: "with", y: ""},
		{n: "07", x: "caffè", y: "è"},
		{n: "08", x: "ciao", y: "oltre"},
		{n: "09", x: "", y: "a"},         // stringa vuota, ricerca non vuota
		{n: "10", x: "with", y: "with"},  // uguaglianza completa
		{n: "11", x: "abcde", y: "de"},   // match nell’ultima posizione possibile
		{n: "12", x: "aaaaa", y: "aaa"},  // sovrapposizioni
		{n: "13", x: "aaaa", y: "aaab"},  // stesso inizio, poi fallisce
		{n: "14", x: "caffè", y: "ffè"},  // ASCII + runa multibyte
		{n: "15", x: "a😀b", y: "😀"},      // indice atteso 1
		{n: "16", x: "😀ciao", y: "ciao"}, // indice atteso 4, non 1
	}

	for _, pair := range cases {
		want := strings.Count(pair.x, pair.y)
		got := Count(pair.x, pair.y)
		if want != got {
			t.Errorf("Count Error %v || Got: %d, Want: %d || Substring: %v", pair.n, got, want, pair.y)
		}
	}
}

func TestIndexRune(t *testing.T) {
	cases := []struct {
		n string
		x string
		y rune
	}{
		{n: "01", x: "somethingverylongwithsomerepetitionwithsomerepetition", y: 'a'},
		{n: "02", x: "somethingverylongwithsomerepetitionwithsomerepetition", y: 's'},
		{n: "03", x: "somethingverylongwithsomerepetitionwithsomerepetition", y: 'r' },
		{n: "04", x: "somethingverylongwithsomerepetitionwithsomerepetition", y: 'w'},
		{n: "05", x: "", y: 'h'},
		{n: "06", x: "with", y: 'i'},
		{n: "07", x: "caffè", y: 'è'},
		{n: "08", x: "ciao", y: 'o'},
		{n: "09", x: "", y: 'g'},         // stringa vuota, ricerca non vuota
		{n: "10", x: "with", y: 'w'},  // uguaglianza completa
		{n: "11", x: "abcde", y: 'f'},   // match nell’ultima posizione possibile
		{n: "12", x: "aaaaa", y: 'a'},  // sovrapposizioni
		{n: "13", x: "aaaa", y: 'a'},  // stesso inizio, poi fallisce
		{n: "14", x: "caffè", y: 'c'},  // ASCII + runa multibyte
		{n: "15", x: "a😀b", y: '😀'},      // indice atteso 1
		{n: "16", x: "😀ciao", y: '😀'}, // indice atteso 4, non 1
		{n: "17", x: "aaaaa", y:'�'},
		{n: "18", x: "aaaaaa\xffb", y:'�'},
	}

	for _, pair := range cases {
		want := strings.IndexRune(pair.x, pair.y)
		got := IndexRune(pair.x, pair.y)
		if want != got {
			t.Errorf("IndexRune Error %v || Got: %d, Want: %d || Substring: %v", pair.n, got, want, pair.y)
		}
	}
}

func TestTrimSpace(t *testing.T) {
	cases := []struct {
		n string
		x string
		//y rune
	}{
		{n: "01", x: " \t\n                Hello,          Gophers \n\t\r\n"},
		{n: "02", x: "\n    \n    \n"},
		{n: "03", x: "\n"},
		{n: "04", x: " \t\n                Hello,          Gophers"},
		{n: "05", x: ""},
		{n: "06", x: "with"},
		{n: "07", x: "caffè"},
		{n: "08", x: "ciao"},
		{n: "09", x: ""},        
		{n: "10", x: "with"},  
		{n: "11", x: "abcde"},
		{n: "12", x: "aaaaa"},  
		{n: "13", x: "aaaa"}, 
		{n: "14", x: "caffè"},
		{n: "15", x: "a😀b"},
		{n: "16", x: "😀ciao"},
	}

	for _, pair := range cases {
		want := strings.TrimSpace(pair.x)
		got := TrimSpace(pair.x)
		if want != got {
			t.Errorf("TrimSpace Error %v || Got: %v, Want: %v", pair.n, got, want)
		}
	}
}

func TestToLower(t *testing.T) {
	cases := []struct {
		n string
		x string
		//y rune
	}{
		{n: "01", x: "QUALCOSAMAIUSCOLO"},
		{n: "02", x: "\nQUALCOSA CON SPAZI"},
		{n: "03", x: "minuscolo"},
		{n: "04", x: " \t\n                Hello,          Gophers"},
		{n: "05", x: "QuAlCoSa"},
		{n: "06", x: "qUaLcOsA"},
		{n: "07", x: "CAFFEè"},
		{n: "08", x: "a😀b"},
		{n: "09", x: "😀ciao"},
	}

	for _, pair := range cases {
		want := strings.ToLower(pair.x)
		got := ToLower(pair.x)
		if want != got {
			t.Errorf("ToLower Error %v || Got: %v, Want: %v", pair.n, got, want)
		}
	}
}

func TestRepeat(t *testing.T) {
	var want string
	var got string
	var check_w bool
	var check_g bool

	cases := []struct {
		n string
		x string
		y int
	}{
		{n: "01", x: "QUALCOSAMAIUSCOLO", y: 0},
		{n: "02", x: "\nQUALCOSA CON SPAZI", y: 2},
		{n: "03", x: "minuscolo", y: 10},
		{n: "04", x: " \t\n                Hello,          Gophers", y: 1},
		{n: "05", x: "QuAlCoSa", y: 5},
		{n: "06", x: "qUaLcOsA", y: 5},
		{n: "07", x: "CAFFEè", y: 3},
		{n: "08", x: "a😀b", y: 8},
		{n: "09", x: "😀ciao", y: 22},
	}

	for _, pair := range cases {
		check_w = true
		got, check_g = Repeat(pair.x, pair.y)
		func() {
			defer func() {
				if recover() != nil {
					check_w = false
					want = ""
				}
			}()
				want = strings.Repeat(pair.x, pair.y)
			}()		
		if want != got || check_g != check_w {
			t.Errorf("Repeat Error %v || Got: %v, Want: %v", pair.n, got, want)
		}
	}
}