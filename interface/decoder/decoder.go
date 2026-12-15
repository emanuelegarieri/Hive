package decoder

import (
	"regexp"
	"strconv"
	"strings"
)

func Decoder(input string) (string, int) {
	var result string
	var builder strings.Builder
	var tracker int

	compiler := regexp.MustCompile(`\[\d+ [^\]\[]+\]`)
	matches := compiler.FindAllStringIndex(input, -1)

	for i := range matches {

		// add potential free text out of the boxes
		if tracker != matches[i][0] {
			builder.WriteString(input[tracker:matches[i][0]])
		}

		start, end := matches[i][0], matches[i][1]     // where the [..] block starts and ends
		inside := input[start+1 : end-1]               // what is inside the block
		countText, text, _ := strings.Cut(inside, " ") // what are the real <count> and <string>
		times, err := strconv.Atoi(countText)
		// <count> is not a whole number of 0 or more
		if err != nil || times < 0 {
			return "", 1
		}

		for range times {
			builder.WriteString(text)
		}
		tracker = matches[i][1]
	}

	if tracker != len(input) {
		builder.WriteString(input[tracker:])
	}
	result = builder.String()
	// <count> and <string> aren't separated by a single space
	// <string> is empty
	// the square brackets are unbalanced or nested
	if strings.Contains(result, "[") || strings.Contains(result, "]") {
		return "", 1
	}
	return result, 0
}

func Encoder(input string) (string, int) {
	var result string
	chars := []rune(input)

	for i := 0; i < len(chars); {

		count := 1
		c := chars[i]

		for j := i + 1; j < len(chars); j++ {
			if chars[j] != c {
				break
			}

			count++
		}

		if count > 5 {
			times := strconv.Itoa(count)
			result = result + "[" + times + " " + string(c) + "]"
		} else {
			result = result + input[i:i+count]
		}

		i += count
	}

	return result, 0
}
