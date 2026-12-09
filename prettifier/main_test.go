package main

import (
	"testing"
	"time"
)

func testLookup() [][]string {
	return [][]string{
		{"name", "iso_country", "municipality", "icao_code", "iata_code", "coordinates"},
		{"Hannover Airport", "DE", "Hannover", "EDDV", "HAJ", "52.46, 9.69"},
		{"Bremen Airport", "DE", "Bremen", "EDDW", "BRE", "53.05, 8.79"},
	}
}

func testLookupCSV() string {
	return "name,iso_country,municipality,icao_code,iata_code,coordinates\n" +
		"Hannover Airport,DE,Hannover,EDDV,HAJ,\"52.46, 9.69\"\n" +
		"Bremen Airport,DE,Bremen,EDDW,BRE,\"53.05, 8.79\"\n"
}

func TestTrimNewLines(t *testing.T) {
	cases := []struct{ input, want string }{
		{"A\vB\fC\rD", "A\nB\nC\nD"},
		{"A\n\n\n\nB", "A\n\nB"},
		{"A\nB", "A\nB"},
	}
	for _, tc := range cases {
		if got := trimNewLines(tc.input); got != tc.want {
			t.Errorf("trimNewLines(%q) = %q; want %q", tc.input, got, tc.want)
		}
	}
}

func TestRunMatch(t *testing.T) {
	lookup := testLookup()
	cases := []struct {
		input  string
		column int
		want   string
	}{
		{"HAJ", 4, "Hannover Airport"},
		{"EDDW", 3, "Bremen Airport"},
		{"ZZZ", 4, "ZZZ"},
	}
	for _, tc := range cases {
		if got := runMatch(tc.input, lookup, tc.column); got != tc.want {
			t.Errorf("runMatch(%q, column %d) = %q; want %q", tc.input, tc.column, got, tc.want)
		}
	}
}

func TestProcessICAO(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"##EDDW", "Bremen Airport"},
		{"##ZZZZ", "##ZZZZ"},
	} {
		if got := processICAO(tc.input, testLookup()); got != tc.want {
			t.Errorf("processICAO(%q) = %q; want %q", tc.input, got, tc.want)
		}
	}
}

func TestProcessIATA(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"#HAJ", "Hannover Airport"},
		{"#ZZZ", "#ZZZ"},
	} {
		if got := processIATA(tc.input, testLookup()); got != tc.want {
			t.Errorf("processIATA(%q) = %q; want %q", tc.input, got, tc.want)
		}
	}
}

func TestProcessDates(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"D(2022-05-09T08:07Z)", "09 May 2022"},
		{"D(2007-02-30T12:30-02:00)", "D(2007-02-30T12:30-02:00)"},
	} {
		if got := processDates(tc.input); got != tc.want {
			t.Errorf("processDates(%q) = %q; want %q", tc.input, got, tc.want)
		}
	}
}

func TestProcessTimes(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"T12(2069-04-24T19:18-02:00)", "07:18PM (-02:00)"},
		{"T24(2032-07-17T04:08+13:00)", "04:08 (+13:00)"},
		{"T12(2007-04-05T12:30-2:00)", "T12(2007-04-05T12:30-2:00)"},
	} {
		if got := processTimes(tc.input); got != tc.want {
			t.Errorf("processTimes(%q) = %q; want %q", tc.input, got, tc.want)
		}
	}
}

func TestTimeFormatter(t *testing.T) {
	parsed, err := time.Parse("2006-01-02T15:04Z07:00", "2024-01-02T19:18+02:00")
	if err != nil {
		t.Fatal(err)
	}
	if got := timeFormatter("T12(...) ", parsed); got != "07:18PM (+02:00)" {
		t.Errorf("timeFormatter(T12) = %q; want 07:18PM (+02:00)", got)
	}
	if got := timeFormatter("T24(...) ", parsed); got != "19:18 (+02:00)" {
		t.Errorf("timeFormatter(T24) = %q; want 19:18 (+02:00)", got)
	}
}

func TestTokenCleaner(t *testing.T) {
	input := "From #HAJ to ##EDDW; unknown #ZZZ; D(2022-05-09T08:07Z) T24(2024-07-23T15:29-11:00)"
	want := "From Hannover Airport to Bremen Airport; unknown #ZZZ; 09 May 2022 15:29 (-11:00)"
	if got := tokenCleaner(input, testLookup()); got != want {
		t.Errorf("tokenCleaner(%q) = %q; want %q", input, got, want)
	}
}

func TestProcessor(t *testing.T) {
	input := "From #HAJ\v\n\n\nTo ##EDDW"
	want := "From Hannover Airport\n\nTo Bremen Airport"
	if got := processor(input, testLookup()); got != want {
		t.Errorf("processor(%q) = %q; want %q", input, got, want)
	}
}

// Other function already report in case of error
