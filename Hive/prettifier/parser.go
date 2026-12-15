package main

import (
	"regexp"
	"strings"
	"time"
)

// Processor runs trimming extra new lines and then for tokens to convert
// Then it returns the output to the main.go
func processor(input string, lookup [][]string) string {
	input = trimNewLines(input)
	output := tokenCleaner(input, lookup)
	return output
}

// It trims all the extra new lines
func trimNewLines(input string) string {
	input = strings.ReplaceAll(input, "\r\n", "\n")
	replacer := strings.NewReplacer("\v", "\n", "\f", "\n", "\r", "\n")
	input = replacer.Replace(input)
	for strings.Contains(input, "\n\n\n") {
		input = strings.ReplaceAll(input, "\n\n\n", "\n\n")
	}
	return input
}

// It run regex on ICAO, IATA, DATES and TIME
// It returns the input with converted tokens
func tokenCleaner(input string, lookup [][]string) string {
	// Compiles for ICAO and IATA codes
	re := regexp.MustCompile(`##[A-Z]{4}|#[A-Z]{3}`)
	// Replace the input token with the airport names
	input = re.ReplaceAllStringFunc(input, func(match string) string {
		if strings.HasPrefix(match, "##") {
			return processICAO(match, lookup)
		}
		return processIATA(match, lookup)
	})

	// Replace the input token with the processed date
	re = regexp.MustCompile(`D\([^\(\)]+\)`)
	input = re.ReplaceAllStringFunc(input, processDates)

	// Replace the input token with the processed time
	re = regexp.MustCompile(`T12\([^\(\)]+\)|T24\([^\(\)]+\)`)
	input = re.ReplaceAllStringFunc(input, processTimes)

	return input
}

// It processes the given ICAO code and gives back the airport name
func processICAO(input string, lookup [][]string) string {
	for i, v := range lookup[0] {
		if v == "icao_code" {
			checker := strings.TrimSpace(runMatch(input[2:], lookup, i))
			if "##"+checker == input {
				return input
			}
			return checker
		}
	}
	return input
}

// It processes the given IATA code and gives back the airport name
func processIATA(input string, lookup [][]string) string {
	for i, v := range lookup[0] {
		if v == "iata_code" {
			checker := strings.TrimSpace(runMatch(input[1:], lookup, i))
			if "#"+checker == input {
				return input
			}
			return checker
		}
	}
	return input
}

// It processes the given date token and gives back the parsed one
func processDates(input string) string {
	t, err := time.Parse("2006-01-02T15:04Z07:00", input[2:len(input)-1])
	if err != nil {
		return input
	}
	return t.Format("02 Jan 2006")
}

// It processes the given time token and gives back the parsed one
func processTimes(input string) string {
	t, err := time.Parse("2006-01-02T15:04Z07:00", input[4:len(input)-1])
	if err != nil {
		return input
	}
	return timeFormatter(input, t)
}

// It formats the date
func timeFormatter(input string, t time.Time) string {
	if strings.HasPrefix(input, "T24") {
		return t.Format("15:04 (-07:00)")
	}
	return t.Format("03:04PM (-07:00)")
}
