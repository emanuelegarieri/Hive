package myfmt

func intToString(x int) string {
	lb := make([]byte, 0)
	result := make([]byte, 0)
	var sign string = "-"

	if x > 0 {
		x = -x
		sign = ""
	}

	if x == 0 {
		return "0"
	}

	for x != 0 {
		rem := -(x % 10)
		x = x / 10
		lb = append(lb, '0'+byte(rem))
	}

	for i := len(lb) - 1; i >= 0; i-- {
		result = append(result, lb[i])
	}
	return sign + string(result)
}

func uint64ToString(x uint64) string {
	lb := make([]byte, 0)
	result := make([]byte, 0)

	if x == 0 {
		return "0"
	}

	for x != 0 {
		rem := x % 10
		x = x / 10
		lb = append(lb, '0'+byte(rem))
	}

	for i := len(lb) - 1; i >= 0; i-- {
		result = append(result, lb[i])
	}
	return string(result)
}

func int64ToString(x int64) string {
	lb := make([]byte, 0)
	result := make([]byte, 0)
	var sign string = "-"

	if x > 0 {
		x = -x
		sign = ""
	}

	if x == 0 {
		return "0"
	}

	for x != 0 {
		rem := -(x % 10)
		x = x / 10
		lb = append(lb, '0'+byte(rem))
	}

	for i := len(lb) - 1; i >= 0; i-- {
		result = append(result, lb[i])
	}
	return sign + string(result)
}

func Sprint(v any) string {
	switch x := v.(type) {
	case nil:
		return "<nil>"

	case string:
		return x

	case bool:
		if x {
			return "true"
		}
		return "false"

	case int:
		return intToString(x)

	case int64:
		return int64ToString(x)

	case uint64:
		return uint64ToString(x)

	case []byte:
		return string(x)

	case error:
		return x.Error()

	default:
		return "%!(unsupported type)"
	}
}
