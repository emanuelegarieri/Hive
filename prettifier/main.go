package main

import (
	"fmt"
	"os"
	"slices"
)

// -----------------------------------------------------------------
// MAIN. It handles the input and the exits
// -----------------------------------------------------------------
func main() {
	// Print helper and exit 0 in case of "go run . -h"
	if len(os.Args) == 2 && os.Args[1] == "-h" {
		fmt.Fprintln(os.Stderr, "itinerary usage:")
		fmt.Fprintln(os.Stderr, "go run . ./input.txt ./output.txt ./airport-lookup.csv")
		os.Exit(0)
	}
	// Print helper and exit 1 in case of wring input command
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "itinerary usage:")
		fmt.Fprintln(os.Stderr, "go run . ./input.txt ./output.txt ./airport-lookup.csv")
		os.Exit(1)
	}

	// Run the program and manage the exit code
	switch processFile(os.Args[1], os.Args[2], os.Args[3]) {
	case 0:
		os.Exit(0)
	case 1:
		fmt.Fprint(os.Stderr, "Input not found.\n")
		os.Exit(1)
	case 2:
		fmt.Fprint(os.Stderr, "Airport lookup not found.\n")
		os.Exit(1)
	case 3:
		fmt.Fprint(os.Stderr, "Airport lookup malformed.\n")
		os.Exit(1)
	case 4:
		fmt.Fprint(os.Stderr, "Output not created.\n")
		os.Exit(1)
	}
}

// -----------------------------------------------------------------
// PROCESS FILE. Handles the 3 files and provide exits to the main
// -----------------------------------------------------------------
func processFile(input, output, csv string) int {
	headers := []string{"name", "iso_country", "municipality", "icao_code", "iata_code", "coordinates"}

	// Process input.txt and return code 1 to main in case of error
	dataTXT, err := os.ReadFile(input)
	if err != nil {
		return 1
	}

	// Process the cvs file (ReadAll), return code 2 in case of error (file not found or wrong input)
	dataCSV, err := readCSVFile(csv)
	if err != nil {
		return 2
	}

	// Recieves the reader and parses it, return code 3 in case of error (malformed)
	// ReadAll from the *csvReader
	lookup, err := parseCSV(dataCSV).ReadAll()
	if err != nil {
		return 3
	}

	//Check if csv is empty and it contains 6 columns, return code 3 in case of error (malformed)
	if len(lookup) == 0 || len(lookup[0]) != 6 {
		return 3
	} else {
		//Check if csv headers are correct and in the proper order, return code 3 in case of error (malformed)
		for _, header := range headers {
			found := slices.Contains(lookup[0], header)
			if !found {
				return 3
			}
		}
		//Check if csv cells are not empty, return code 3 in case of error (malformed)
		for i := range lookup {
			for j := range lookup[0] {
				if lookup[i][j] == "" {
					return 3
				}
			}
		}
	}

	// Send thr processed input.txt and csv to the parser funcion
	finalText := processor(string(dataTXT), lookup)
	fmt.Print(finalText)
	// Write in the output file and return code 4 in case of error
	err = os.WriteFile(output, []byte(finalText), 0644)
	if err != nil {
		return 4
	}
	// Return code 4 to the main funcion
	return 0
}

// check for IATA and ICOA for capital letter only
