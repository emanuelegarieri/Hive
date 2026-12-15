package main

import (
	"fmt"
	"slices"
)

type House struct {
	Surface         float64
	Bedrooms        uint
	HasAGarden      bool
	DistanceToMetro float64
}

func main() {
	houses := []House{
		{50, 3, true, 2},
		{70, 1, false, 100},
		{50, 2, false, 5},
		{50, 3, true, 10},
	}

	SortHouses(houses)
	fmt.Println(houses)
}

func SortHouses(houses []House) {

	comparison := []func(House, House) int{
		surface, bedrooms, garden, distance,
	}

	slices.SortFunc(houses, func(a, b House) int {
		for _, compare := range comparison {
			if compare(a, b) != 0 {
				return compare(a, b)
			}
		}
		return 0
	})
}

func surface(a, b House) int {
	if a.Surface < b.Surface {
		return -1
	} else if a.Surface == b.Surface {
		return 0
	}
	return 1
}

func bedrooms(a, b House) int {
	if a.Bedrooms < b.Bedrooms {
		return -1
	} else if a.Bedrooms == b.Bedrooms {
		return 0
	}
	return 1
}

func garden(a, b House) int {
	if !a.HasAGarden && b.HasAGarden {
		return -1
	} else if a.HasAGarden == b.HasAGarden {
		return 0
	}
	return 1
}

func distance(a, b House) int {
	if a.DistanceToMetro > b.DistanceToMetro {
		return -1
	} else if a.DistanceToMetro == b.DistanceToMetro {
		return 0
	}
	return 1
}
