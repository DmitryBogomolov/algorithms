package sorting

// MergeToInsertionCutoff defines threshold when merge sort is switched to insertion sort.
const MergeToInsertionCutoff = 7

func mergeCore[T any](target []T, aux []T, lo int, hi int, isOrd IsOrdFunc[T]) {
	if hi-lo <= MergeToInsertionCutoff {
		insertionCore(target, lo, hi, isOrd)
		return
	}
	mid := (lo + hi) / 2
	mergeCore(target, aux, lo, mid, isOrd)
	mergeCore(target, aux, mid+1, hi, isOrd)
	mergeJoin(target, aux, lo, mid, hi, isOrd)
}

func mergeJoin[T any](target []T, aux []T, lo int, mid int, hi int, isOrd IsOrdFunc[T]) {
	for i := lo; i <= hi; i++ {
		aux[i] = target[i]
	}
	k1, k2 := lo, mid+1
	for i := lo; i <= hi; i++ {
		var val T
		if k1 > mid {
			val = aux[k2]
			k2++
		} else if k2 > hi {
			val = aux[k1]
			k1++
		} else if isOrd(aux[k1], aux[k2]) {
			val = aux[k1]
			k1++
		} else {
			val = aux[k2]
			k2++
		}
		target[i] = val
	}
}

// Merge sorts using *Merge sort* algorithm.
// https://algs4.cs.princeton.edu/22mergesort/
func Merge[C ~[]T, T any](target C, isOrd IsOrdFunc[T]) {
	aux := make([]T, len(target))
	mergeCore(target, aux, 0, len(target)-1, isOrd)
}
