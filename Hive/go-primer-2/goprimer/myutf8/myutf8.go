package myutf8

func ValidRune(r rune) bool {
	if r < 0 || r > 0x10FFFF || (r >= 0xD800 && r <= 0xDFFF) {
		return false
	}
	return true
}

func RuneLen(r rune) int {
	if !ValidRune(r) {
		return -1
	}
	switch {
	case r >= 0 && r <= 0x007F:
		return 1
	case r > 0x007F && r <= 0x07FF:
		return 2
	case r > 0x07FF && r <= 0xFFFF:
		return 3
	case r > 0xFFFF && r <= 0x10FFFF:
		return 4
	default:
		return -1
	}
}

func EncodeRune(p []byte, r rune) (int, bool) {
	if ValidRune(r) {
		if (r >> 7) == 0 {
			if len(p) >= 1 {
				p[0] = byte(r)
				return 1, true
			}
			return 0, false
		}
		if (r >> 11) == 0 {
			if len(p) >= 2 {
				p[1] = byte(r)&((1<<6)-1) | 1<<7
				p[0] = byte(r>>6) | 1<<7 | 1<<6
				return 2, true
			}
			return 0, false
		}
		if (r >> 16) == 0 {
			if len(p) >= 3 {
				p[2] = byte(r)&((1<<6)-1) | 1<<7
				p[1] = byte(r>>6)&((1<<6)-1) | 1<<7
				p[0] = byte(r>>12) | 1<<7 | 1<<6 | 1<<5
				return 3, true
			}
			return 0, false
		}
		if (r >> 21) == 0 {
			if len(p) >= 4 {
				p[3] = byte(r)&((1<<6)-1) | 1<<7
				p[2] = byte(r>>6)&((1<<6)-1) | 1<<7
				p[1] = byte(r>>12)&((1<<6)-1) | 1<<7
				p[0] = byte(r>>18) | 1<<7 | 1<<6 | 1<<5 | 1<<4
				return 4, true
			}
			return 0, false
		}
	}
	r = 0xFFFD
	return EncodeRune(p, r)
}

func AppendRune(p []byte, r rune) []byte {
	var buf [4]byte
	needed, _ := EncodeRune(buf[:], r)
	for x := range needed {
		p = append(p, buf[x])
	}
	return p
}
