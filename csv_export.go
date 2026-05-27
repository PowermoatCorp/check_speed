package main

import (
	"encoding/csv"
	"os"
	"runtime"
	"strconv"
	"time"

	"check_speed/core"
)

const csvFile = "TestSat_results.csv"

var csvHeaders = []string{
	"時間",
	"程式版本",
	"作業系統",
	"CPU型號",
	"CPU核心數",
	"CPU分數",
	"CPU滿分",
	"CPU評級",
	"RAM容量(GB)",
	"RAM分數",
	"RAM滿分",
	"RAM評級",
	"DISK分數",
	"DISK滿分",
	"DISK評級",
	"總分",
	"總滿分",
	"總評級",
}

// gradeOnly 回傳純文字等級（不含 emoji 說明，方便 CSV）
func gradeOnly(total, max int) string {
	pct := float64(total) / float64(max) * 100
	switch {
	case pct >= 90:
		return "S"
	case pct >= 75:
		return "A"
	case pct >= 55:
		return "B"
	case pct >= 35:
		return "C"
	case pct >= 20:
		return "D"
	default:
		return "F"
	}
}

func categorySum(cat core.Category, results []core.BenchResult) (total, max int) {
	for _, r := range results {
		if r.Category == cat {
			total += r.Score
			max += 9999
		}
	}
	return
}

// ramGB 回傳實體 RAM 容量（GB），可依平台覆寫
var ramGB = func() string { return "-" }

func saveCSV(results []core.BenchResult, totalScore, totalMax int) error {
	cpuScore, cpuMax := categorySum(core.CategoryCPU, results)
	ramScore, ramMax := categorySum(core.CategoryRAM, results)
	diskScore, diskMax := categorySum(core.CategoryDisk, results)

	// 偵測 CPU 型號
	cpuModel := getCPUModel()

	row := []string{
		time.Now().Format("2006-01-02 15:04:05"),
		version,
		runtime.GOOS,
		cpuModel,
		strconv.Itoa(runtime.NumCPU()),
		strconv.Itoa(cpuScore),
		strconv.Itoa(cpuMax),
		gradeOnly(cpuScore, cpuMax),
		ramGB(),
		strconv.Itoa(ramScore),
		strconv.Itoa(ramMax),
		gradeOnly(ramScore, ramMax),
		strconv.Itoa(diskScore),
		strconv.Itoa(diskMax),
		gradeOnly(diskScore, diskMax),
		strconv.Itoa(totalScore),
		strconv.Itoa(totalMax),
		gradeOnly(totalScore, totalMax),
	}

	// 檔案不存在 → 建立並寫入標頭
	needHeader := false
	if _, err := os.Stat(csvFile); os.IsNotExist(err) {
		needHeader = true
	}

	f, err := os.OpenFile(csvFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	w := csv.NewWriter(f)
	if needHeader {
		if err := w.Write(csvHeaders); err != nil {
			return err
		}
	}
	if err := w.Write(row); err != nil {
		return err
	}
	w.Flush()
	return w.Error()
}
