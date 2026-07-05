package value

func Ternary[T any](cond bool, tValue T, fValue T) T {
	if cond {
		return tValue
	}
	return fValue
}
