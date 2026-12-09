package myslices

func isEqual(n int) bool { return n%2 == 0 }

func double(n int) int { return n * 2 }

func IntsEqual(s1, s2 []int) bool {
	if len(s1) != len(s2) {
		return false
	}
	for i := range s1 {
		if s1[i] != s2[i] {
			return false
		}
	}
	return true
}

func IntsClone(s []int) []int {
	clone := make([]int, len(s))
	copy(clone, s)
	return clone
}

func IntsInsert(s []int, i int, v []int) ([]int, bool) {

	if i > len(s) {
		return nil, false
	}

	clone := make([]int, len(s)+len(v))
	copy(clone[:i], s[:i])
	copy(clone[i:i+len(v)], v)
	copy(clone[i+len(v):], s[i:])
	return clone, true
}

func IntsMax(s []int) (int, bool) {

	clone := IntsClone(s)

	if len(s) == 0 || s == nil {
		return 0, false
	}

	for i := range s {
		for j := i + 1; j < len(s); j++ {
			if s[i] < s[j] {
				s[j], s[i] = s[i], s[j]
			}
		}
		clone = append(clone, s[i])
	}
	return clone[len(s)], true
}

func IntsDeleteFunc(s []int, del func(int) bool) []int {

	var pos int

	if len(s) == 0 {
		return []int{}
	}

	for i := range s {
		if !del(s[i]) {
			s[pos] = s[i]
			pos++
		}
	}
	clear(s[pos:])
	return s[:pos]
}

func IntsFilter(s []int, keep func(int) bool) []int {

	var new []int

	for i := range s {
		if keep(s[i]) {
			new = append(new, s[i])
		}
	}
	return new
}

func IntsMap(s []int, f func(int) int) []int {

	new := make([]int, len(s))

	for i := range s {
		new[i] = f(s[i])
	}
	return new
}
