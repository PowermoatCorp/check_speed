package core

import (
	"sort"
	"time"
)

type Category string

const (
	CategoryCPU  Category = "CPU"
	CategoryRAM  Category = "RAM"
	CategoryDisk Category = "DISK"
)

type BenchResult struct {
	Category Category
	Name     string
	Duration time.Duration
	Score    int
}

// BenchFunc 湋試函式簽名
type BenchFunc func() BenchResult

// BenchEntry 儲存湋試及執行選項
type BenchEntry struct {
	Fn        BenchFunc
	SingleRun bool // true = 不重複執行（適用 DISK 等耗時湋試）
}

var registry []BenchEntry

// Register CPU/RAM 用：暖機 1 次 + 正式 3 次取中位數
func Register(f BenchFunc) {
	registry = append(registry, BenchEntry{Fn: f, SingleRun: false})
}

// RegisterSingle DISK 用：只跟 1 次（避免重複寫入大檔）
func RegisterSingle(f BenchFunc) {
	registry = append(registry, BenchEntry{Fn: f, SingleRun: true})
}

// All 回傳湋試函式清單
func All() []BenchFunc {
	var out []BenchFunc
	for _, e := range registry {
		e := e
		if e.SingleRun {
			out = append(out, e.Fn)
		} else {
			out = append(out, func() BenchResult {
				e.Fn() // 暖機
				runs := [3]BenchResult{e.Fn(), e.Fn(), e.Fn()}
				sort.Slice(runs[:], func(a, b int) bool {
					return runs[a].Score < runs[b].Score
				})
				return runs[1] // 中位數
			})
		}
	}
	return out
}

func Clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
