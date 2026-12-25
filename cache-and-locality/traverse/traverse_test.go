package traverse

import (
	"fmt"
	"testing"
)

var sink int64

// m は n 行 n 列の表を、1本の並びに置いたもの。
// (i 行, j 列) は m[i*n+j] にある。
func sumRows(m []int64, n int) int64 {
	var s int64
	for i := range n {
		for j := range n {
			s += m[i*n+j]
		}
	}
	return s
}

func sumColumns(m []int64, n int) int64 {
	var s int64
	for j := range n {
		for i := range n {
			s += m[i*n+j]
		}
	}
	return s
}

func BenchmarkSum(b *testing.B) {
	orders := []struct {
		name string
		f    func([]int64, int) int64
	}{
		{"rows", sumRows},
		{"columns", sumColumns},
	}
	for _, n := range []int{64, 512, 4096} {
		m := make([]int64, n*n)
		for i := range m {
			m[i] = int64(i)
		}
		for _, o := range orders {
			b.Run(fmt.Sprintf("n=%d/%s", n, o.name), func(b *testing.B) {
				for b.Loop() {
					sink = o.f(m, n)
				}
				b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(n*n), "ns/element")
			})
		}
	}
}
