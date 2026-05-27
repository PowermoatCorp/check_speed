package main

import (
	"fmt"
	"runtime"
	"time"

	"check_speed/core"
	_ "check_speed/cpu"
	_ "check_speed/disk"
	_ "check_speed/ram"
)

const version = "v2.1.4"

func grade(total, max int) string {
	pct := float64(total) / float64(max) * 100
	switch {
	case pct >= 90:
		return "S  🏆 (旗艦級)"
	case pct >= 75:
		return "A  🥇 (高效能)"
	case pct >= 55:
		return "B  🥈 (中高效能)"
	case pct >= 35:
		return "C  🥉 (中等)"
	case pct >= 20:
		return "D  (低效能)"
	default:
		return "F  (極低效能)"
	}
}

func printCategory(cat core.Category, results []core.BenchResult) {
	var items []core.BenchResult
	for _, r := range results {
		if r.Category == cat {
			items = append(items, r)
		}
	}
	if len(items) == 0 {
		return
	}
	total := 0
	fmt.Printf("\n  ► %s\n", cat)
	fmt.Printf("  %-32s  %10s  %6s\n", "────────────────────────────────", "──────────", "──────")
	for _, r := range items {
		fmt.Printf("  %-32s  %10s  %6d\n", r.Name, r.Duration.Round(time.Millisecond), r.Score)
		total += r.Score
	}
	fmt.Printf("  %s小計: %d / %d  評級：%s\n", string(cat), total, len(items)*9999, grade(total, len(items)*9999))
}

func main() {
	fmt.Println("╔══════════════════════════════════════════════════════════╗")
	fmt.Printf("║          Go System Benchmark  %-26s║\n", version)
	fmt.Println("╚══════════════════════════════════════════════════════════╝")
	fmt.Printf("  CPU 核心數：%d\n", runtime.NumCPU())
	fmt.Printf("  Go 版本：  %s\n", runtime.Version())

	fmt.Println("\n  執行測試中，請稍候...")
	var results []core.BenchResult
	for _, f := range core.All() {
		r := f()
		if r.Duration > 0 {
			fmt.Printf("  ✔ %-32s  %s\n", r.Name, r.Duration.Round(time.Millisecond))
		} else {
			fmt.Printf("  - %-32s  (預留)\n", r.Name)
		}
		results = append(results, r)
	}

	printCategory(core.CategoryCPU, results)
	printCategory(core.CategoryRAM, results)
	printCategory(core.CategoryDisk, results)

	total := 0
	for _, r := range results {
		total += r.Score
	}
	max := len(results) * 9999
	fmt.Printf("\n  總分: %d / %d  評級：%s\n\n", total, max, grade(total, max))

	// 匯出 CSV
	if err := saveCSV(results, total, max); err != nil {
		fmt.Printf("  ⚠ CSV 匯出失敗：%v\n", err)
	} else {
		fmt.Printf("  📄 結果已儲存至 %s\n\n", csvFile)
	}
}
