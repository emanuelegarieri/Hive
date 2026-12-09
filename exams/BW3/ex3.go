// package main

// import "fmt"

// func main() {
// 	fmt.Println(AddDays("2024-12-31", 60))
// }

func AddDays(date string, days int) (string, bool) {
	var strYear string
	var year int
	var strMonth string
	var month int
	var strDay string
	var day int

	for i, v := range date {
		if v >= '0' && v <= '9' {
			strYear += string(rune(date[i]))
			continue
		}
		if date[i] != '-' || len(strYear) != 4 {
			return "", false
		}
		date = date[len(strYear)+1:]
		break
	}

	for i := range strYear {
		year += int(rune(strYear[i])) - '0'
		if i != len(strYear)-1 {
			year *= 10
		}
	}

	for i, v := range date {
		if v >= '0' && v <= '9' {
			strMonth += string(rune(date[i]))
			continue
		}
		if date[i] != '-' || len(strMonth) != 2 {
			return "", false
		}
		date = date[len(strMonth)+1:]
		break
	}

	for i := range strMonth {
		month += int(rune(strMonth[i])) - '0'
		if i != len(strMonth)-1 {
			month *= 10
		}
	}

	for i, v := range date {
		if v >= '0' && v <= '9' {
			strDay += string(rune(date[i]))
			continue
		}
		date = date[len(strDay):]
		break
	}

	for i := range strDay {
		day += int(rune(strDay[i])) - '0'
		if i != len(strDay)-1 {
			day *= 10
		}
	}

	monthMaxDays := [12]int{
		31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31,
	}

	if isBis(year) {
		monthMaxDays[1] = 29
	}

	if month > 12 || month < 1 || year > 9999 || year < 0 || day < 1 || day > monthMaxDays[month-1] {
		return "", false
	}

	adjust := day + days

	for adjust > monthMaxDays[month-1] {
		if isBis(year) {
			monthMaxDays[1] = 29
		} else {
			monthMaxDays[1] = 28
		}
		adjust -= monthMaxDays[month-1]
		month += 1
		for month > 12 {
			month -= 12
			year += 1
			if isBis(year) {
				monthMaxDays[1] = 29
			} else {
				monthMaxDays[1] = 28
			}
		}
		if year > 9999 {
			return "", false
		}
	}

	for adjust < 1 {
		if isBis(year) {
			monthMaxDays[1] = 29
		} else {
			monthMaxDays[1] = 28
		}
		if month == 1 {
			month = 12
			year -= 1
			if isBis(year) {
				monthMaxDays[1] = 29
			} else {
				monthMaxDays[1] = 28
			}
			if year < 0 {
				return "", false
			}
		} else {
			month -= 1
		}

		adjust = monthMaxDays[month-1] + adjust
	}

	strYear = string(rune(year%10) + '0')
	year /= 10
	strYear = string(rune(year%10)+'0') + strYear
	year /= 10
	strYear = string(rune(year%10)+'0') + strYear
	year /= 10
	strYear = string(rune(year%10)+'0') + strYear

	strMonth = string(rune(month%10) + '0')
	month /= 10
	strMonth = string(rune(month%10)+'0') + strMonth

	strDay = string(rune(adjust%10) + '0')
	adjust /= 10
	strDay = string(rune(adjust%10)+'0') + strDay

	result := strYear + "-" + strMonth + "-" + strDay
	if len(result) == 10 {
		return result, true
	}
	return "", false
}

func isBis(year int) bool {
	var bis bool

	if year%400 == 0 || (year%4 == 0 && year%100 != 0) {
		bis = true
	}

	return bis
}
