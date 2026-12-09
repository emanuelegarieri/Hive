// package main

// import (
// 	"fmt"
// 	"strings"
// )

func main() {
	fmt.Println(ParsePassengerLine("BK-132456|Ada Lovelace|12C"))
	fmt.Println(ParsePassengerLine("BK-132456| |12C"))
	fmt.Println(ParsePassengerLine("BK-132456|Ada Lovelace"))
}

type Passenger struct {
	BookingID string
	Name      string
	Seat      string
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
