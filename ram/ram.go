package ram

import (
"fmt"
"math/rand"
"runtime"
"sync"
"time"
"unsafe"

"check_speed/core"
)

func init() {
core.Register(sequentialBandwidth)
core.Register(multiCoreBandwidth)
core.Register(randomAccess)
core.Register(memoryLatency)
core.Register(memoryStress)
}

// ── 1. 單核循序頻寬：連續寫入+讀取 1GB，測量記憶體頻寬
func sequentialBandwidth() core.BenchResult {
const size = 1024 * 1024 * 1024 // 1 GB
buf := make([]byte, size)

start := time.Now()
// 循序寫入
for i := range buf {
buf[i] = byte(i)
}
// 循序讀取
sum := 0
for _, v := range buf {
sum += int(v)
}
_ = sum
elapsed := time.Since(start)

// 寫+讀共 2GB，計算 GB/s
gbps := float64(2) / elapsed.Seconds()
score := core.Clamp(int(gbps*1000), 0, 9999)

return core.BenchResult{
Category: core.CategoryRAM,
Name:     fmt.Sprintf("循序頻寬 (%.1f GB/s)", gbps),
Duration: elapsed,
Score:    score,
}
}

// ── 2. 多核心並行頻寬：所有核心同時讀寫，測試記憶體控制器壓力
func multiCoreBandwidth() core.BenchResult {
cores := runtime.NumCPU()
const blockSize = 256 * 1024 * 1024 // 每核 256MB
bufs := make([][]byte, cores)
for i := range bufs {
bufs[i] = make([]byte, blockSize)
}

var wg sync.WaitGroup
start := time.Now()
for c := 0; c < cores; c++ {
wg.Add(1)
go func(buf []byte) {
defer wg.Done()
// 寫入
for i := range buf {
buf[i] = byte(i)
}
// 讀取
sum := 0
for _, v := range buf {
sum += int(v)
}
_ = sum
}(bufs[c])
}
wg.Wait()
elapsed := time.Since(start)

totalGB := float64(cores) * float64(blockSize) * 2 / (1024 * 1024 * 1024)
gbps := totalGB / elapsed.Seconds()
score := core.Clamp(int(gbps*300), 0, 9999)

return core.BenchResult{
Category: core.CategoryRAM,
Name:     fmt.Sprintf("多核頻寬 %d核 (%.1f GB/s)", cores, gbps),
Duration: elapsed,
Score:    score,
}
}

// ── 3. 隨機存取（cache miss 壓力）
func randomAccess() core.BenchResult {
const count = 32 * 1024 * 1024 // 256MB (int64)
buf := make([]int64, count)
for i := range buf {
buf[i] = int64(i)
}

rng := rand.New(rand.NewSource(42))
idx := make([]int, 8_000_000)
for i := range idx {
idx[i] = rng.Intn(count)
}

start := time.Now()
var acc int64
for _, i := range idx {
acc += buf[i]
}
_ = acc
elapsed := time.Since(start)

nsPerOp := int(elapsed.Nanoseconds() / int64(len(idx)))
score := core.Clamp(10_000_000/(nsPerOp+1), 0, 9999)

return core.BenchResult{
Category: core.CategoryRAM,
Name:     fmt.Sprintf("隨機存取 (%dns/op)", nsPerOp),
Duration: elapsed,
Score:    score,
}
}

// ── 4. 記憶體延遲（指標鏈 pointer chasing）
func memoryLatency() core.BenchResult {
const n = 8 * 1024 * 1024 // 64MB
type node struct {
next *node
_    [56]byte
}
nodes := make([]node, n)

rng := rand.New(rand.NewSource(99))
perm := rng.Perm(n)
for i := 0; i < n-1; i++ {
nodes[perm[i]].next = &nodes[perm[i+1]]
}
nodes[perm[n-1]].next = &nodes[perm[0]]

const steps = 10_000_000
start := time.Now()
cur := &nodes[0]
for i := 0; i < steps; i++ {
cur = cur.next
}
_ = unsafe.Pointer(cur)
elapsed := time.Since(start)

nsPerOp := int(elapsed.Nanoseconds() / int64(steps))
score := core.Clamp(10_000_000/(nsPerOp+1), 0, 9999)

return core.BenchResult{
Category: core.CategoryRAM,
Name:     fmt.Sprintf("記憶體延遲 (%dns/op)", nsPerOp),
Duration: elapsed,
Score:    score,
}
}

// ── 5. 記憶體壓力測試：反覆配置/釋放 + 多核同時寫入，持續 10 秒
func memoryStress() core.BenchResult {
cores := runtime.NumCPU()
duration := 10 * time.Second
const blockSize = 128 * 1024 * 1024 // 每核 128MB

var (
mu         sync.Mutex
totalBytes int64
wg         sync.WaitGroup
)

start := time.Now()
deadline := start.Add(duration)

for c := 0; c < cores; c++ {
wg.Add(1)
go func() {
defer wg.Done()
local := int64(0)
for time.Now().Before(deadline) {
buf := make([]byte, blockSize)
// 全力寫入
for i := range buf {
buf[i] = byte(i * 3)
}
// 讀取驗證
s := 0
for _, v := range buf {
s += int(v)
}
_ = s
local += int64(blockSize) * 2
buf = nil
}
mu.Lock()
totalBytes += local
mu.Unlock()
}()
}
wg.Wait()
elapsed := time.Since(start)

gbps := float64(totalBytes) / (1024 * 1024 * 1024) / elapsed.Seconds()
score := core.Clamp(int(gbps*200), 0, 9999)

return core.BenchResult{
Category: core.CategoryRAM,
Name:     fmt.Sprintf("壓力測試 10s (%.1f GB/s)", gbps),
Duration: elapsed,
Score:    score,
}
}
