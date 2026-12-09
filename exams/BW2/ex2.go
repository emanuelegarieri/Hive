// package main

// import (
// 	"fmt"
// 	"strconv"
// 	"strings"
// )

func main() {
	fmt.Println(ParsePassengerManifest(
		`BK-123456|Ada Lovelace|12C
   



		BK-000001|Ada Lovelace|12Z
			BK-654321|Grace Hopper|7A
		BK-123456|Ada L.|14F`))
}

type Passenger struct {
	BookingID string
	Name      string
	Seat      string
}

func ParsePassengerManifest(block string) (map[string]Passenger, []int) {

	var p Passenger
	var check bool
	list := []string{}
	validMap := make(map[string]Passenger)
	wrong := []int{}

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
	for i := range list {
		list[i] = strings.TrimSpace(list[i])
		p, check = ParsePassengerLine(list[i])
		if !check {
			wrong = append(wrong, i+1)
		} else if !checkSeat(p.Seat) {
			continue
		} else {
			validMap[p.BookingID] = p
		}
	}
	return validMap, wrong
}

func checkSeat(s string) bool {

	if s[len(s)-1] < 'A' || s[len(s)-1] > 'F' {
		return false
	}
	s = s[:len(s)-1]
	_, err := strconv.Atoi(s)
	if err != nil {
		return false
	}
	return true
}

func ParsePassengerLine(line string) (Passenger, bool) {

	var p Passenger

	if strings.Count(line, "|") != 2 {
		return p, false
	}

	p.BookingID = strings.TrimSpace(strings.Split(line, "|")[0])
	p.Name = strings.TrimSpace(strings.Split(line, "|")[1])
	p.Seat = strings.TrimSpace(strings.Split(line, "|")[2])

	if p.BookingID == "" || p.Name == "" || p.Seat == "" {
		return Passenger{}, false
	}

	return p, true
}
