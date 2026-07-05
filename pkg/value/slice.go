package value

func Index[T any](slice []T, i int, value T) T {
	if i < len(slice) {
		return slice[i]
	}
	return value
}
