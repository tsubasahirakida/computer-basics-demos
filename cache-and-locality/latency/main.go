// latency は、使うデータの大きさを変えながら、
// 1回のメモリ読み出しにかかる時間を測ります。
package main

import (
	"fmt"
	"math/rand/v2"
	"time"
)

const (
	lineSize = 128          // キャッシュラインの大きさ（バイト）
	stride   = lineSize / 8 // int64 で数えた、1ライン分の要素数
	steps    = 20_000_000
)

var sink int

// chain は、1ラインに1か所ずつ「次に読む位置」を書いた並びを作る。
// 読む順はばらばらで、全部を1回ずつ通って最初に戻る。
func chain(bytes int) []int {
	lines := bytes / lineSize
	order := rand.Perm(lines)
	next := make([]int, lines*stride)
	for i, line := range order {
		next[line*stride] = order[(i+1)%lines] * stride
	}
	return next
}

func measure(next []int) float64 {
	p := 0
	// 1周して、キャッシュに入る分は入れておく
	for range len(next) / stride {
		p = next[p]
	}
	start := time.Now()
	for range steps {
		p = next[p]
	}
	elapsed := time.Since(start)
	sink = p
	return float64(elapsed.Nanoseconds()) / steps
}

func main() {
	sizes := []int{
		32 << 10, 64 << 10, 128 << 10, 256 << 10, 1 << 20, 4 << 20,
		8 << 20, 16 << 20, 32 << 20, 64 << 20, 256 << 20,
	}
	fmt.Println("size      ns/read")
	for _, s := range sizes {
		next := chain(s)
		best := measure(next)
		for range 2 {
			best = min(best, measure(next))
		}
		fmt.Printf("%-8s %7.1f\n", human(s), best)
	}
}

func human(b int) string {
	if b >= 1<<20 {
		return fmt.Sprintf("%dMB", b>>20)
	}
	return fmt.Sprintf("%dKB", b>>10)
}
