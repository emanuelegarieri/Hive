package mymaps

func Equal(m1, m2 map[string]int) bool {
	if len(m1) != len(m2) {
		return false
	}
	for k, i := range m1 {
		j, ok := m2[k]
		if ok && j == i {
			continue
		}
		return false
	}
	return true
}

func Clone(m map[string]int) map[string]int {
	if m == nil {
		return nil
	}

	clone := map[string]int{}
	for k, v := range m {
		clone[k] = v
	}
	return clone
}

func Clear(m map[string]int) {
	for k := range m {
		delete(m, k)
	}
}
