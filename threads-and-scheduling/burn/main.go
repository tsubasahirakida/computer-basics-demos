// 約5ミリ秒ぶんの計算を 200 回くり返し、1回ごとの時間を測る。
// Linux のコンテナの中で、CPU の上限を付けたときと比べる。
package main

import (
	"fmt"
	"os"
	"runtime"
	"slices"
	"strings"
	"time"
)

var sink uint64

func work(n int) {
	x := uint64(1)
	for range n {
		x = x*6364136223846793005 + 1
	}
	sink = x
}

// cgroup のファイルから、指定した項目の行だけを返す
func read(path string, keys ...string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return err.Error()
	}
	var out []string
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		if len(keys) == 0 || slices.Contains(keys, strings.Fields(line)[0]) {
			out = append(out, line)
		}
	}
	return strings.Join(out, ", ")
}

func main() {
	fmt.Println("NumCPU:", runtime.NumCPU(), "GOMAXPROCS:", runtime.GOMAXPROCS(0))
	fmt.Println("cpu.max:", read("/sys/fs/cgroup/cpu.max"))

	// 5ミリ秒に相当する回数を決める（100万回の時間から計算する）。
	// 上限に止められる前の短い時間で、数回測って一番速い値を使う
	best := time.Hour
	for range 5 {
		start := time.Now()
		work(1_000_000)
		best = min(best, time.Since(start))
	}
	n := int(1_000_000 * (5 * time.Millisecond) / best)

	keys := []string{"nr_periods", "nr_throttled", "throttled_usec"}
	before := read("/sys/fs/cgroup/cpu.stat", keys...)

	times := make([]time.Duration, 200)
	total := time.Now()
	for i := range times {
		start := time.Now()
		work(n)
		times[i] = time.Since(start)
	}
	elapsed := time.Since(total)

	after := read("/sys/fs/cgroup/cpu.stat", keys...)

	slow := 0
	for _, t := range times {
		if t > 20*time.Millisecond {
			slow++
		}
	}
	slices.Sort(times)
	fmt.Printf("合計 %.2f秒  中央値 %.1fms  最大 %.1fms  20ms超 %d回\n",
		elapsed.Seconds(),
		times[len(times)/2].Seconds()*1000,
		times[len(times)-1].Seconds()*1000,
		slow)
	fmt.Println("前:", before)
	fmt.Println("後:", after)
}
