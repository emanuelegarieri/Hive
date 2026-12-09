package main

import (
	"bytes"
	"encoding/csv"
	"io"
	"os"
)

// It matches the cleaned token with the csv corrispondent csv code and gives back the airport name
func runMatch(input string, lookup [][]string, token int) string {
	for i := range lookup {
		if lookup[i][token] == input {
			for j, v := range lookup[0] {
				if v == "name" {
					return lookup[i][j]
				}
			}
		}
	}
	return input
}

// CSV reader
func readCSVFile(filename string) ([]byte, error) {
	// Open file
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	// Read all the rows
	data, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// Parse the csv slice of bytes and gives back the reader to main.go
func parseCSV(data []byte) *csv.Reader {
	reader := csv.NewReader(bytes.NewReader(data))
	return reader
}
