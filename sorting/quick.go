package sorting

import (
	"math/rand"
)

// QuickToInsertionCutoff defines threshold when quick sort is switched to insertion sort.
const QuickToInsertionCutoff = 11

func partition[T any](target []T, lo int, hi int, isOrd IsOrdFunc[T]) (int, int) {
	lt := lo
	gt := hi
	for i := lo + 1; i <= gt; {
		if isOrd(target[i], target[lt]) {
			swap(target, lt, i)
			lt++
			i++
		} else if isOrd(target[lt], target[i]) {
			swap(target, i, gt)
			gt--
		} else {
			i++
		}
	}
	return lt, gt
}

func quickCore[T any](target []T, lo int, hi int, isOrd IsOrdFunc[T]) {
	if hi-lo <= QuickToInsertionCutoff {
		insertionCore(target, lo, hi, isOrd)
		return
	}
	lt, gt := partition(target, lo, hi, isOrd)
	quickCore(target, lo, lt-1, isOrd)
	quickCore(target, gt+1, hi, isOrd)
}

// Quick sorts using *Quick sort* algorithm.
// https://algs4.cs.princeton.edu/23quicksort/
func Quick[C ~[]T, T any](target C, isOrd IsOrdFunc[T]) {
	rand.Shuffle(len(target), func(i, j int) { swap(target, i, j) })
	quickCore(target, 0, len(target)-1, isOrd)
}
