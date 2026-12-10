//package main

// import (
// 	"time"
// )

func FormatSessionTime(input string) string {
	t, err := time.Parse("2006-01-02 15:04", input)
	if err != nil {
		return ""
	}
	output := t.Format("2 January 2006, 03:04")
	return output
}
