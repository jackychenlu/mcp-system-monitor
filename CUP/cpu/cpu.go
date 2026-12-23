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
	
	// 获取CPU使用率。总使用率也由各核心算出：
	// macOS 会缓存全机的统计值，短时间内取两次可能完全相同，算出来就是 0。
	percents, err := cpu.Percent(sampleInterval, true)
	if err != nil {
		return nil, err
	}
	if perCPU {
		info.PerCPU = percents
	} else {
		for _, percent := range percents {
			info.Percent += percent / float64(len(percents))
		}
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