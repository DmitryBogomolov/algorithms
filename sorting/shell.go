package sorting

// Shell sorts using *Shell sort* algorithm.
// https://algs4.cs.princeton.edu/21elementary/
func Shell[C ~[]T, T any](target C, isOrd IsOrdFunc[T]) {
	length := len(target)
	h := 1
	for h < length/3 {
		h = 3*h + 1
	}
	for h >= 1 {
		for i := h; i < length; i++ {
			for j := i; j >= h && isOrd(target[j], target[j-h]); j -= h {
				swap(target, j, j-h)
			}
		}
		h /= 3
	}
}
