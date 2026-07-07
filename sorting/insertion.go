package sorting

func insertionCore[T any](target []T, lo int, hi int, isOrd IsOrdFunc[T]) {
	for i := lo; i <= hi; i++ {
		for j := i; j > 0 && isOrd(target[j], target[j-1]); j-- {
			swap(target, j, j-1)
		}
	}
}

// Insertion sorts using *Insertion sort* algorithm.
// https://algs4.cs.princeton.edu/21elementary/
func Insertion[C ~[]T, T any](target C, isOrd IsOrdFunc[T]) {
	insertionCore(target, 0, len(target)-1, isOrd)
}
