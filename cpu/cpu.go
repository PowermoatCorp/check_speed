package cpu

import (
	"crypto/md5"
	"fmt"
	"math"
	"math/big"
	"runtime"
	"sort"
	"time"

	"check_speed/core"
)

func init() {
	core.Register(fibonacci)
	core.Register(piFloat)
	core.Register(mathFuncs)
	core.Register(bigInt)
	core.Register(hashMD5)
	core.Register(sortInts)
	core.Register(parallel)
}

func fibonacci() core.BenchResult {
	n := 500_000_000
	start := time.Now()
	a, b := 0, 1
	for i := 0; i < n; i++ {
		a, b = b, a+b
	}
	_ = a
	elapsed := time.Since(start)
	return core.BenchResult{
		Category: core.CategoryCPU,
		Name:     "整數運算 (Fibonacci)",
		Duration: elapsed,
		Score:    core.Clamp(int(1_000_000_000/(elapsed.Microseconds()+1)), 0, 9999),
	}
}

func piFloat() core.BenchResult {
	iter := 1_000_000_000
	start := time.Now()
	pi := 0.0
	for i := 0; i < iter; i++ {
		if i%2 == 0 {
			pi += 1.0 / float64(2*i+1)
		} else {
			pi -= 1.0 / float64(2*i+1)
		}
	}
	_ = pi * 4
	elapsed := time.Since(start)
	return core.BenchResult{
		Category: core.CategoryCPU,
		Name:     "浮點運算 (π Leibniz)",
		Duration: elapsed,
		Score:    core.Clamp(int(5_000_000_000/(elapsed.Microseconds()+1)), 0, 9999),
	}
}

func mathFuncs() core.BenchResult {
	iter := 200_000_000
	start := time.Now()
	x := 1.0
	for i := 1; i <= iter; i++ {
		x = math.Sqrt(float64(i)) + math.Sin(float64(i)) + math.Cos(float64(i)) + math.Log(float64(i)+1)
	}
	_ = x
	elapsed := time.Since(start)
	return core.BenchResult{
		Category: core.CategoryCPU,
		Name:     "數學函數 (sqrt/sin/cos/log)",
		Duration: elapsed,
		Score:    core.Clamp(int(800_000_000/(elapsed.Microseconds()+1)), 0, 9999),
	}
}

func bigInt() core.BenchResult {
	n := 20_000
	start := time.Now()
	result := big.NewInt(1)
	for i := 2; i <= n; i++ {
		result.Mul(result, big.NewInt(int64(i)))
	}
	_ = result
	elapsed := time.Since(start)
	return core.BenchResult{
		Category: core.CategoryCPU,
		Name:     "大整數運算 (階乘)",
		Duration: elapsed,
		Score:    core.Clamp(int(200_000_000/(elapsed.Microseconds()+1)), 0, 9999),
	}
}

func hashMD5() core.BenchResult {
	iter := 10_000_000
	data := []byte("GitHub Copilot CPU Benchmark Test 2026")
	start := time.Now()
	for i := 0; i < iter; i++ {
		h := md5.New()
		h.Write(data)
		_ = h.Sum(nil)
	}
	elapsed := time.Since(start)
	return core.BenchResult{
		Category: core.CategoryCPU,
		Name:     "雜湊運算 (MD5)",
		Duration: elapsed,
		Score:    core.Clamp(int(3_000_000_000/(elapsed.Microseconds()+1)), 0, 9999),
	}
}

func sortInts() core.BenchResult {
	n := 5_000_000
	arr := make([]int, n)
	for i := range arr {
		arr[i] = (i*1000003 + 7) % n
	}
	start := time.Now()
	sort.Ints(arr)
	_ = arr
	elapsed := time.Since(start)
	return core.BenchResult{
		Category: core.CategoryCPU,
		Name:     "排序運算 (5M 整數)",
		Duration: elapsed,
		Score:    core.Clamp(int(100_000_000/(elapsed.Microseconds()+1)), 0, 9999),
	}
}

func parallel() core.BenchResult {
	iter := 1_000_000_000
	cores := runtime.NumCPU()
	ch := make(chan float64, cores)
	start := time.Now()
	perCore := iter / cores
	for c := 0; c < cores; c++ {
		go func(offset int) {
			x := 0.0
			for i := 0; i < perCore; i++ {
				x += math.Sqrt(float64(offset + i + 1))
			}
			ch <- x
		}(c * perCore)
	}
	sum := 0.0
	for c := 0; c < cores; c++ {
		sum += <-ch
	}
	_ = sum
	elapsed := time.Since(start)
	return core.BenchResult{
		Category: core.CategoryCPU,
		Name:     fmt.Sprintf("多核心並行 (%d 核心)", cores),
		Duration: elapsed,
		Score:    core.Clamp(int(3_000_000_000/(elapsed.Microseconds()+1)), 0, 9999),
	}
}
