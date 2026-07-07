package sorting

func heapSink[T any](target []T, pos int, len int, isOrd IsOrdFunc[T]) {
	for k := pos; 2*k <= len; {
		p := 2 * k
		if p < len && isOrd(target[p-1], target[p]) {
			p++
		}
		if !isOrd(target[k-1], target[p-1]) {
			break
		}
		swap(target, k-1, p-1)
		k = p
	}
}

// Heap sorts using *Heap sort* algorithm.
// https://algs4.cs.princeton.edu/24pq/
func Heap[C ~[]T, T any](target C, isOrd IsOrdFunc[T]) {
	length := len(target)
	for k := length / 2; k >= 1; k-- {
		heapSink(target, k, length, isOrd)
	}
	for length > 1 {
		swap(target, 0, length-1)
		length--
		heapSink(target, 1, length, isOrd)
	}
}
