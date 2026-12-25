package branch

import (
	"math/rand/v2"
	"slices"
	"testing"
)

var sink int

// 128 以上の値が出たら、その値を表に数える。
//
//go:noinline
func count(data []uint8, hist *[256]int) {
	for _, v := range data {
		if v >= 128 {
			hist[v]++
		}
	}
}

// 比較用：128 以上の値を合計するだけ。
//
//go:noinline
func sumIf(data []uint8) int {
	s := 0
	for _, v := range data {
		if v >= 128 {
			s += int(v)
		}
	}
	return s
}

func benchSumIf(b *testing.B, data []uint8) {
	for b.Loop() {
		sink = sumIf(data)
	}
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(len(data)), "ns/element")
}

func BenchmarkSumIfRandom(b *testing.B) {
	benchSumIf(b, random())
}

func BenchmarkSumIfSorted(b *testing.B) {
	data := random()
	slices.Sort(data)
	benchSumIf(b, data)
}

func bench(b *testing.B, data []uint8) {
	var hist [256]int
	for b.Loop() {
		count(data, &hist)
	}
	sink = hist[200]
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(len(data)), "ns/element")
}

func random() []uint8 {
	data := make([]uint8, 1<<20)
	r := rand.New(rand.NewPCG(1, 2))
	for i := range data {
		data[i] = uint8(r.IntN(256))
	}
	return data
}

func BenchmarkRandom(b *testing.B) {
	bench(b, random())
}

func BenchmarkSorted(b *testing.B) {
	data := random()
	slices.Sort(data)
	bench(b, data)
}
