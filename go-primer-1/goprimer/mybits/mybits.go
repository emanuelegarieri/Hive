package mybits

func OnesCount32(x uint32) int {
	count := 0
	for x != 0 {
		x &= x - 1
		count++
	}
	return count
}

func Len32(x uint32) int {
	length := 0
	for x != 0 {
		x >>= 1
		length++
	}
	return length
}

func RotateLeft32(x uint32, k int) uint32 {
	shift := k % 32

	if shift == 0 {
		return x
	}

	if shift < 0 {
		// -1 = 1
		shift = -shift
		// How many turn around from the leftmost position
		callback := x << (32 - shift)
		// Normal move to the RIGHT (cause the shift was negative)
		chunk := x >> shift
		return callback | chunk
	} else {

		// How many turn around from the leftmost position
		callback := x >> (32 - shift)
		// Normal move to the RIGHT (cause the shift was negative)
		chunk := x << shift
		return callback | chunk
	}

}

func Reverse32(x uint32) uint32 {
	var result uint32
	for range 32 {
		result = (result << 1) | (x & 1)
		x >>= 1
	}
	return result
}

func ReverseBytes32(x uint32) uint32 {
	var result uint32
	for range 4 {
		result = (result << 8) | (x & 255)
		x >>= 8
	}
	return result
}

