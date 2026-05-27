//go:build windows

package main

import (
"fmt"
"syscall"
"unsafe"
)

func getCPUModel() string {
// 讀取登錄檔 HARDWARE\DESCRIPTION\System\CentralProcessor\0\ProcessorNameString
var hKey syscall.Handle
keyPath, _ := syscall.UTF16PtrFromString(`HARDWARE\DESCRIPTION\System\CentralProcessor\0`)
err := syscall.RegOpenKeyEx(syscall.HKEY_LOCAL_MACHINE, keyPath, 0, syscall.KEY_READ, &hKey)
if err != nil {
return "unknown"
}
defer syscall.RegCloseKey(hKey)

valueName, _ := syscall.UTF16PtrFromString("ProcessorNameString")
var dataType uint32
var buf [256]uint16
bufSize := uint32(unsafe.Sizeof(buf))
err = syscall.RegQueryValueEx(hKey, valueName, nil, &dataType, (*byte)(unsafe.Pointer(&buf[0])), &bufSize)
if err != nil {
return "unknown"
}
return syscall.UTF16ToString(buf[:])
}

type memoryStatusEx struct {
dwLength                uint32
dwMemoryLoad            uint32
ullTotalPhys            uint64
ullAvailPhys            uint64
ullTotalPageFile        uint64
ullAvailPageFile        uint64
ullTotalVirtual         uint64
ullAvailVirtual         uint64
ullAvailExtendedVirtual uint64
}

func init() {
ramGB = func() string {
kernel32 := syscall.NewLazyDLL("kernel32.dll")
globalMemoryStatusEx := kernel32.NewProc("GlobalMemoryStatusEx")
var ms memoryStatusEx
ms.dwLength = uint32(unsafe.Sizeof(ms))
ret, _, _ := globalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&ms)))
if ret == 0 {
return "-"
}
return fmt.Sprintf("%.1f", float64(ms.ullTotalPhys)/(1024*1024*1024))
}
}
