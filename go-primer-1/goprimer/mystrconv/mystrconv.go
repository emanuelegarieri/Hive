package mystrconv

func StrToUint64(s string, base int) (uint64, bool) {

	if base < 2 || base > 36 || len(s) == 0 {
		return 0, false
	}

	var result uint64
	var digit uint64
	max := ^uint64(0)
	b := uint64(base)

	for _, n := range s {

		switch {
		case n >= '0' && n <= '9':
			digit = uint64(n - '0')
		case n >= 'a' && n <= 'z':
			digit = uint64(n-'a') + 10
		case n >= 'A' && n <= 'Z':
			digit = uint64(n-'A') + 10
		default:
			return 0, false
		}

		if digit >= b {
			return 0, false
		}

		if result > (max-digit)/b {
			return 0, false
		}

		result = result*b + digit
	}

	return result, true
}

func FormatUint(u uint64, base int) (string, bool) {

	check := false
	if base < 2 || base > 36 {
		return "", false
	}
	check = true

	var result string
	template36 := "0123456789abcdefghijklmnopqrstuvwxyz"

	for {
		// until is not the last check
		if u >= uint64(base) {
			remainder := u % uint64(base)
			result = string(template36[remainder]) + result
			u = u / uint64(base)
			continue
			// if it's the last check
		} else {
			remainder := u % uint64(base)
			result = string(template36[remainder]) + result
			break
		}
	}
	return result, check
}

func FormatInt(i int64, base int) (string, bool) {
	var sign string
	if i < 0 {
		sign = "-"
		i *= -1
	}

	value, check := FormatUint(uint64(i), base)
	if check == false {
		return "", false
	}

	return (sign + value), check
}

func ParseUint(s string, base int, bitSize int) (uint64, bool) {

	value, check := StrToUint64(s, base)

	if bitSize < 0 || bitSize > 64 ||
		!check ||
		bitSize > 0 && bitSize < 64 && value>>bitSize != 0 {
		return 0, false
	}

	return value, true
}

func Atoi(s string) (int, bool) {

	var negative bool
	var result int
	max := ^uint64(0) >> 1

	if s == "" {
		return 0, false
	}

	if s[0] == '+' || s[0] == '-' {
		if s[0] == '-' {
			negative = true
		}
		s = s[1:]
	}

	value, check := ParseUint(s, 10, 64)

	if check == false {
		return 0, false
	}

	if negative {
		if value <= max+1 {
			result = int(value) * -1
		} else {
			return 0, false
		}
	}

	if !negative {
		if value <= max {
			result = int(value)
		} else {
			return 0, false
		}
	}

	return result, true
}
