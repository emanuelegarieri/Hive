package mysort

// Defining Interface and what methods are needed in order to let them belong to it
type Interface interface {
	Len() int
	Less(i, j int) bool
	Swap(i, j int)
}

// Function receiving data from the runners functions and modifies the parameters
func Sort(data Interface) {

	length := data.Len()

	for range length {
		for i := length - 1; i >= 1; i-- {
			if data.Less(i, i-1) {
				data.Swap(i, i-1)
			}
		}
	}
}

// ------------------------------------
// Defining IntSlice and its methods
// ------------------------------------
type IntSlice []int

// Method Len of IntSlice
func (x IntSlice) Len() int {
	return len(x)
}

// Method Less of IntSlice
func (x IntSlice) Less(i, j int) bool {
	return x[i] < x[j]
}

// Method Swap of IntSlice
func (x IntSlice) Swap(i, j int) {
	x[i], x[j] = x[j], x[i]
}

// ------------------------------------
// Defining Float64Slice and its methods
// ------------------------------------
type Float64Slice []float64

// Method Len of Float64Slice
func (x Float64Slice) Len() int {
	return len(x)
}

// Method Less of Float64Slice
func (x Float64Slice) Less(i, j int) bool {
	return x[i] < x[j] ||
		isNaN(x[i]) && !isNaN(x[j])
}

// Method Swap of Float64Slice
func (x Float64Slice) Swap(i, j int) {
	x[i], x[j] = x[j], x[i]
}

// ------------------------------------
// Runners
// ------------------------------------

// Ints runs for Int
func Ints(x []int) {
	Sort(IntSlice(x))
}

// Float64s runs for float64
func Float64s(x []float64) {
	Sort(Float64Slice(x))
}

func isNaN(x float64) bool {
	return x != x
}
