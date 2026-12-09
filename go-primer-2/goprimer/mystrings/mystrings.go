package mystrings

import (
	"goprimer/myunicode"
	"goprimer/myutf8"
)

func itcontains(s, substr string) (bool, int) {
	// If the string is empty
	if s == "" {
		if substr == "" {
			return false, 0
		}
		return false, -1
	}
	// If only the substring is empty
	if substr == "" {
		return false, 0
	}

	// For each value of s in the boundary of the last possible value before the lenght of the substring
	for p := 0; p <= len(s)-len(substr); p++ {
		// create an empty list of bytes long as much as it's substring
		check := make([]byte, len(substr))
		if s[p] == substr[0] {
			// for the lenght of the substring
			for q := 0; q < len(substr); q++ {
				// until it's valid, we add to the list the bytes (otherwise we get error using runes of 2+ bytes)
				if s[p+q] == substr[q] {
					check[q] = substr[q]
				} else {
					break
				}
			}
			if string(check) == substr {
				return true, p
			}
		}
	}
	return false, -1
}

func Index(s, substr string) int {
	_, position := itcontains(s, substr)
	return position
}

func HasPrefix(s, prefix string) bool {
	exists, position := itcontains(s, prefix)
	if exists && position == 0 || prefix == "" {
		return true
	}
	return false
}

func Cut(s, sep string) (before, after string, found bool) {
	if sep == "" {
		return sep, s, true
	}
	exists, position := itcontains(s, sep)
	if exists {
		return s[:position], s[position+len(sep):], true
	}
	return s, "", false
}

func Count(s, substr string) int {
	var count int
	if substr == "" {
		return len(s) + 1
	}
	for {
		exists, position := itcontains(s, substr)
		if exists {
			count += 1
			s = s[position+len(substr):]
		} else {
			return count
		}
	}
}

func IndexRune(s string, r rune) int {

	for p, k := range(s) {
		if k == 65533 {
			return p
		}
	}
	
	exists, position := itcontains(s, string(r))

	if !exists {
		return -1
	}

	return position
}

func TrimSpace(s string) string {

	var start int
	var end int

	for p, r := range s {
		if myunicode.IsSpace(r) {
			// trimming spaces on the left
			if p == start {
				start = p + myutf8.RuneLen(r)
				continue
			}
			// the first space after trimming the start, if any
			if end == 0 {
				end = p
			}
			// end reset in case of no space in the next p
		} else {
			end = 0
		}
	}
	// If we have only spaces
	if end == 0 {
		end = len(s)
	}

	return s[start:end]
}

func ToLower(s string) string {
	var new_s []rune
	
	for _, v := range s {
		if myunicode.IsUpper(v) {
			v = v + 'a' - 'A'
		}
		new_s = append(new_s, v)
 	}
	return string(new_s)
}

func Repeat(s string, count int) (string, bool) {
	var new_s string	
	if count < 0 {
		return "", false
	}
	if count == 0 {
		return "", true
	}
	for range count {
		new_s += s
	}
	return new_s, true
}
