package disk

import (
"fmt"
"math/rand"
"os"
"time"

"check_speed/core"
)

const testFile = "testsat_disk_tmp.bin"

func init() {
core.RegisterSingle(seqWrite)
core.RegisterSingle(seqRead)
core.RegisterSingle(randomRW)
}

// 1. 循序寫入：寫入 1GB，測量寫入速度
func seqWrite() core.BenchResult {
const size = 1 * 1024 * 1024 * 1024
const chunk = 4 * 1024 * 1024

f, err := os.OpenFile(testFile, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
if err != nil {
return core.BenchResult{Category: core.CategoryDisk, Name: "循序寫入 (錯誤)"}
}
defer f.Close()

buf := make([]byte, chunk)
for i := range buf {
buf[i] = byte(i)
}
start := time.Now()
written := 0
for written < size {
n, err := f.Write(buf)
if err != nil {
break
}
written += n
}
f.Sync()
elapsed := time.Since(start)

mbps := float64(written) / (1024 * 1024) / elapsed.Seconds()
score := core.Clamp(int(mbps*5), 0, 9999)
return core.BenchResult{
Category: core.CategoryDisk,
Name:     fmt.Sprintf("循序寫入 (%.0f MB/s)", mbps),
Duration: elapsed,
Score:    score,
}
}

// 2. 循序讀取：讀回剛寫入的 1GB
func seqRead() core.BenchResult {
const chunk = 4 * 1024 * 1024

f, err := os.Open(testFile)
if err != nil {
return core.BenchResult{Category: core.CategoryDisk, Name: "循序讀取 (錯誤)"}
}
defer func() {
f.Close()
os.Remove(testFile)
}()

buf := make([]byte, chunk)
start := time.Now()
total := 0
for {
n, err := f.Read(buf)
total += n
if err != nil {
break
}
}
elapsed := time.Since(start)

mbps := float64(total) / (1024 * 1024) / elapsed.Seconds()
score := core.Clamp(int(mbps*3), 0, 9999)
return core.BenchResult{
Category: core.CategoryDisk,
Name:     fmt.Sprintf("循序讀取 (%.0f MB/s)", mbps),
Duration: elapsed,
Score:    score,
}
}

// 3. 隨機讀寫：512MB 檔，隨機 4KB 塊 10000 次
func randomRW() core.BenchResult {
const fileSize = 512 * 1024 * 1024
const blockSize = 4 * 1024
const ops = 10_000
tmpFile := "testsat_rand_tmp.bin"

f, err := os.OpenFile(tmpFile, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0644)
if err != nil {
return core.BenchResult{Category: core.CategoryDisk, Name: "隨機讀寫 (錯誤)"}
}
defer func() {
f.Close()
os.Remove(tmpFile)
}()

buf := make([]byte, blockSize)
blocks := fileSize / blockSize
for i := 0; i < blocks; i++ {
f.Write(buf)
}
f.Sync()

rng := rand.New(rand.NewSource(42))
start := time.Now()
for i := 0; i < ops; i++ {
offset := int64(rng.Intn(blocks)) * blockSize
if i%2 == 0 {
f.ReadAt(buf, offset)
} else {
f.WriteAt(buf, offset)
}
}
f.Sync()
elapsed := time.Since(start)

iops := int(float64(ops) / elapsed.Seconds())
score := core.Clamp(iops/5, 0, 9999)
return core.BenchResult{
Category: core.CategoryDisk,
Name:     fmt.Sprintf("隨機讀寫 4K (%d IOPS)", iops),
Duration: elapsed,
Score:    score,
}
}
