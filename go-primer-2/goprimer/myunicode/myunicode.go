package myunicode

func IsDigit(r rune) bool {
	if r >= '0' && r <= '9' {
		return true
	}
	return false
}

func IsLetter(r rune) bool {
	if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' {
		return true
	}
	return false
}

func IsSpace(r rune) bool {
	switch r {
	case '\t', '\n', '\v', '\f', '\r', ' ':
		return true
	}
	return false
}

func IsUpper(r rune) bool {
	if r >= 'A' && r <= 'Z' {
		return true
	}
	return false
}

func IsLower(r rune) bool {
	if r >= 'a' && r <= 'z' {
		return true
	}
	return false
}

func IsPunct(r rune) bool {
	switch {
	case r >= 33 && r <= 47 && r != 36 && r != 43:
		return true
	case r == 58 || r == 59 || r == 63 || r == 64:
		return true
	case r >= 91 && r <= 95 && r != 94:
		return true
	case r >= 123 && r <= 125 && r != 124:
		return true
	}
	return false
}

func IsControl(r rune) bool {
	if r >= 0 && r <= 31 || r == 127 {
		return true
	}
	return false
}

func ToUpper(r rune) rune {
	if IsLower(r) {
		return r - 'a' + 'A'
	}
	return r
}

func ToLower(r rune) rune {
	if IsUpper(r) {
		return r - 'A' + 'a'
	}
	return r
}
