package sorting_test

import (
	"math/rand"
	"slices"
	"testing"

	. "github.com/DmitryBogomolov/algorithms/sorting"
	"github.com/stretchr/testify/assert"
)

type sortFunc = func([]any, IsOrdFunc[any])
type sortDesc struct {
	name string
	f    sortFunc
}

var sampleData []int

var items = []sortDesc{
	{"Insertion", Insertion[[]any, any]},
	{"Shell", Shell[[]any, any]},
	{"Quick", Quick[[]any, any]},
	{"Heap", Heap[[]any, any]},
	{"Merge", Merge[[]any, any]},
}

func init() {
	sampleData = make([]int, 10000)
	for i := 0; i < len(sampleData); i++ {
		sampleData[i] = rand.Intn(100)
	}
}

func getData() []any {
	data := make([]any, len(sampleData))
	for i := range sampleData {
		data[i] = sampleData[i]
	}
	return data
}

func less(lhs, rhs any) bool { return lhs.(int) < rhs.(int) }

func TestMethods(t *testing.T) {
	for _, item := range items {
		t.Run(item.name, func(t *testing.T) {
			target := getData()
			item.f(target, less)
			assert.True(t, slices.IsSortedFunc(target, func(lhs, rhs any) int {
				return lhs.(int) - rhs.(int)
			}))
		})
	}
}

func BenchmarkMethods(b *testing.B) {
	for _, item := range items {
		b.Run(item.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				b.StopTimer()
				target := getData()
				b.StartTimer()
				item.f(target, less)
			}
		})
	}
}
