package sorting

import "slices"

// MergeToInsertionCutoff defines threshold when merge sort is switched to insertion sort.
const MergeToInsertionCutoff = 7

func mergeCore[T any](src []T, dst []T, lo int, hi int, isOrd IsOrdFunc[T]) {
	if hi-lo <= MergeToInsertionCutoff {
		insertionCore(dst, lo, hi, isOrd)
		return
	}
	mid := (lo + hi) / 2
	mergeCore(dst, src, lo, mid, isOrd)
	mergeCore(dst, src, mid+1, hi, isOrd)

	if isOrd(src[mid], src[mid+1]) {
		for i := lo; i <= hi; i++ {
			dst[i] = src[i]
		}
		return
	}

	mergeJoin(src, dst, lo, mid, hi, isOrd)
}

func mergeJoin[T any](src []T, dst []T, lo int, mid int, hi int, isOrd IsOrdFunc[T]) {
	k1, k2 := lo, mid+1
	for i := lo; i <= hi; i++ {
		var val T
		if k1 > mid {
			val = src[k2]
			k2++
		} else if k2 > hi {
			val = src[k1]
			k1++
		} else if isOrd(src[k1], src[k2]) {
			val = src[k1]
			k1++
		} else {
			val = src[k2]
			k2++
		}
		dst[i] = val
	}
}

// Merge sorts using *Merge sort* algorithm.
// https://algs4.cs.princeton.edu/22mergesort/
func Merge[C ~[]T, T any](target C, isOrd IsOrdFunc[T]) {
	aux := slices.Clone(target)
	mergeCore(target, aux, 0, len(target)-1, isOrd)
}
