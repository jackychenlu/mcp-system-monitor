package memory

import (
	"github.com/shirou/gopsutil/v3/mem"
)

// MemoryInfo 包含内存相关的所有信息
type MemoryInfo struct {
	VirtualMemory *mem.VirtualMemoryStat `json:"virtual_memory"`
	SwapMemory    *mem.SwapMemoryStat    `json:"swap_memory"`
}

// GetMemoryInfo 获取内存信息
func GetMemoryInfo() (*MemoryInfo, error) {
	info := &MemoryInfo{}

	// 获取虚拟内存信息
	virtualMemory, err := mem.VirtualMemory()
	if err != nil {
		return nil, err
	}
	info.VirtualMemory = virtualMemory

	// 获取交换内存信息
	swapMemory, err := mem.SwapMemory()
	if err != nil {
		return nil, err
	}
	info.SwapMemory = swapMemory

	return info, nil
} 