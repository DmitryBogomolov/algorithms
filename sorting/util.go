package sorting

// IsOrdFunc provides sorting order.
type IsOrdFunc[T any] func(T, T) bool

func swap[T any](slice []T, i, j int) {
	slice[i], slice[j] = slice[j], slice[i]
}
