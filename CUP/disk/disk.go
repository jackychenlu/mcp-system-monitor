package disk

import (
	"github.com/shirou/gopsutil/v3/disk"
)

// DiskInfo 包含磁盘相关的所有信息
type DiskInfo struct {
	Usage         *disk.UsageStat   `json:"usage"`
	Partitions    []disk.PartitionStat `json:"partitions,omitempty"`
	IOCounters    map[string]disk.IOCountersStat `json:"io_counters,omitempty"`
}

// GetDiskInfo 获取磁盘信息
func GetDiskInfo(path string, allPartitions bool) (*DiskInfo, error) {
	info := &DiskInfo{}

	// 获取指定路径的磁盘使用情况
	usage, err := disk.Usage(path)
	if err != nil {
		return nil, err
	}
	info.Usage = usage

	// 如果需要获取所有分区信息
	if allPartitions {
		partitions, err := disk.Partitions(true)
		if err != nil {
			return nil, err
		}
		info.Partitions = partitions

		// 获取IO统计信息
		ioCounters, err := disk.IOCounters()
		if err != nil {
			return nil, err
		}
		info.IOCounters = ioCounters
	}

	return info, nil
} 