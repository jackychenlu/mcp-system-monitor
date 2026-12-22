package cpu

import (
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
)

// sampleInterval 是计算使用率的取样时间。
// 不能用 0：那会和程序启动时比较，只执行一次的程序几乎没有间隔可算。
const sampleInterval = 200 * time.Millisecond

// CPUInfo 包含CPU相关的所有信息
type CPUInfo struct {
	Percent    float64   `json:"percent"`
	Count      int       `json:"count"`
	PerCPU     []float64 `json:"per_cpu,omitempty"`
	CPUInfo    []cpu.InfoStat
}

// GetCPUInfo 获取CPU信息
func GetCPUInfo(perCPU bool) (*CPUInfo, error) {
	info := &CPUInfo{}
	
	// 获取CPU使用率
	if perCPU {
		percent, err := cpu.Percent(sampleInterval, true)
		if err != nil {
			return nil, err
		}
		info.PerCPU = percent
	} else {
		percent, err := cpu.Percent(sampleInterval, false)
		if err != nil {
			return nil, err
		}
		info.Percent = percent[0]
	}

	// 获取CPU核心数
	count, err := cpu.Counts(true)
	if err != nil {
		return nil, err
	}
	info.Count = count

	// 获取详细的CPU信息
	cpuInfo, err := cpu.Info()
	if err != nil {
		return nil, err
	}
	info.CPUInfo = cpuInfo

	return info, nil
} 