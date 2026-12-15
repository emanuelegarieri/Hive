package main

import "fmt"

func main() {
	players := []Player{
		{Name: "Charlie", Score: 42},
		{Name: "Alice", Score: 100},
		{Name: "Bob", Score: 42},
		{Name: "Diana", Score: 75},
	}
	winners, median, average := ComputeStats(players)
	fmt.Println(winners, median, average)
}

type Player struct {
	Name  string
	Score int
}

func ComputeStats(players []Player) (winners []string, median, average float64) {

	var bests = []string{}

	if len(players) == 0 {
		return nil, 0, 0
	} else if len(players) == 1 {
		return bests, 1, 1
	}

	for p := 0; p <= len(players)-2; p++ {
		for c := p + 1; p <= len(players)-1; {
			// if p >= c
			if players[p].Score >= players[c].Score {

				// if the last c
				if c == len(players)-1 {
					if players[p].Score == players[c].Score {
						bests = append(bests, players[p].Name, players[c].Name)
					} else {
						bests = append(bests, players[p].Name)
					}

				} else {
					c++
					continue
				}

			} else {
				possibility := players[c].Name
			}
		}
		bests = append(bests, players[p].Name)
	}
	return bests, 2, 2
}

// Implement ComputeStats, which takes a slice of players and returns:
// - all players tied for first place (highest score), in no particular order
// - the median score
// - the average score
// Computing the median will require sorting the scores first. You may implement any sorting algorithm you like. Your code will be tested with relatively short slices, so it doesn't have to be very efficient.

// Return nil, 0, 0 for an empty list.

// ComputeStats([]Player{
//     {Name: "Charlie", Score: 42},
//     {Name: "Alice", Score: 100},
//     {Name: "Bob", Score: 42},
//     {Name: "Diana", Score: 75},
// })
// // -> []string{"Alice"}, 58.5, 64.75

// ComputeStats([]Player{
//     {Name: "Charlie", Score: 100},
//     {Name: "Alice", Score: 100},
//     {Name: "Bob", Score: 42},
// })
// -> []string{"Alice", "Charlie"}, 100, 80.666

// Reference
// The median of a list of numbers is its middle value: there are as many values above and below. The easiest way to compute the median is to first sort the list of numbers, which puts the median at center of the array. For a list with an even number of values, the median is the average of the two middle values.
// - [90, 10, 20] → median is 20
// - [30, 100, 10, 20] → median is (20 + 30) / 2 = 25.0
// The average of a list of numbers is the sum of all values divided by the count of values.
// - [90, 10, 20] → average is (90 + 10 + 20) / 3 = 40.0
// - [30, 100, 10, 20] → average is (30 + 100 + 10 + 20) / 4 = 40.0
