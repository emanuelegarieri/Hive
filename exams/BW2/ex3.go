package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println(DecodeSeatMap(
		`12:3E2O1E
   
bad line
			7:1O1E2O
			3:0E2O
	3:0E:2O
			3:0E 2O
			3:1E1O`))
}

func DecodeSeatMap(block string) (map[int][]bool, []int) {
	validMap := make(map[int][]bool)
	wrong := []int{}
	var before strings.Builder
	var after strings.Builder

	replacer := strings.NewReplacer(
		"\v", "\n",
		"\f", "\n",
		"\r", "\n",
		"\t", "\n",
	)
	block = replacer.Replace(block)

	for strings.Contains(block, "\n\n") {
		block = strings.ReplaceAll(block, "\n\n", "\n")
	}
	for strings.Contains(block, "  ") {
		block = strings.ReplaceAll(block, "  ", " ")
	}

	list = strings.Split(block, "\n")

	return validMap, wrong
}

// true if occupied
// only 1 :
// integers >= 1 no grather than maxInt
// leading 0 ok
// ignore empty lines after trimming
// trim
// no spaces in the seat code
// if repeat, report and the last one win
// empty run-lenght part is invalid
// count followed by E or O and count maxInt
