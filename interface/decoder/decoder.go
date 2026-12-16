// Package decoder provides functions for encoding and decoding text.
package decoder

import (
	"regexp"
	"strconv"
	"strings"
)

// Decode expands encoded text into its original representation.
func Decode(input string) (string, int) {
	var builder strings.Builder
	var pos int

	pattern := regexp.MustCompile(`\[\d+ [^\]\[]+\]`)
	matches := pattern.FindAllStringIndex(input, -1)

	for _, match := range matches {
		start, end := match[0], match[1]

		if pos != start {
			builder.WriteString(input[pos:start])
		}

		inside := input[start+1 : end-1]

		// The regular expression guarantees that the separator exists.
		countText, text, _ := strings.Cut(inside, " ")

		times, err := strconv.Atoi(countText)
		if err != nil || times < 0 {
			return "", 1
		}

		for range times {
			builder.WriteString(text)
		}

		pos = end
	}

	if pos != len(input) {
		builder.WriteString(input[pos:])
	}

	result := builder.String()

	// Remaining brackets indicate malformed encoding.
	if strings.Contains(result, "[") || strings.Contains(result, "]") {
		return "", 1
	}

	return result, 0
}

// Encode compresses sequences of more than five identical characters.
func Encode(input string) (string, int) {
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
			result += "[" + times + " " + string(c) + "]"
		} else {
			result += string(chars[i : i+count])
		}

		i += count
	}

	return result, 0
}
