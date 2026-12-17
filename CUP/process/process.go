package process

import (
	"sort"

	"github.com/shirou/gopsutil/v3/process"
)

// ProcessInfo 包含进程相关的所有信息
type ProcessInfo struct {
	Processes []ProcessDetail `json:"processes"`
	Total     int            `json:"total"`
}

// ProcessDetail 包含单个进程的详细信息
type ProcessDetail struct {
	PID        int32   `json:"pid"`
	Name       string  `json:"name"`
	CPU        float64 `json:"cpu_percent"`
	Memory     float32 `json:"memory_percent"`
	Status     string  `json:"status"`
	CreateTime int64   `json:"create_time"`
}

// GetProcessInfo 获取进程信息
func GetProcessInfo(pid int32, limit int, sortBy string) (*ProcessInfo, error) {
	info := &ProcessInfo{}

	// 如果指定了PID，只返回该进程的信息
	if pid > 0 {
		p, err := process.NewProcess(pid)
		if err != nil {
			return nil, err
		}
		detail, err := getProcessDetail(p)
		if err != nil {
			return nil, err
		}
		info.Processes = []ProcessDetail{*detail}
		info.Total = 1
		return info, nil
	}

	// 获取所有进程
	processes, err := process.Processes()
	if err != nil {
		return nil, err
	}

	// 获取每个进程的详细信息
	details := make([]ProcessDetail, 0, len(processes))
	for _, p := range processes {
		if detail, err := getProcessDetail(p); err == nil {
			details = append(details, *detail)
		}
	}

	// 根据指定字段排序
	sort.Slice(details, func(i, j int) bool {
		switch sortBy {
		case "cpu":
			return details[i].CPU > details[j].CPU
		case "memory":
			return details[i].Memory > details[j].Memory
		case "pid":
			return details[i].PID < details[j].PID
		case "name":
			return details[i].Name < details[j].Name
		default:
			return details[i].CPU > details[j].CPU
		}
	})

	// 限制返回数量
	if limit > 0 && limit < len(details) {
		details = details[:limit]
	}

	info.Processes = details
	info.Total = len(processes)
	return info, nil
}

// getProcessDetail 获取单个进程的详细信息
func getProcessDetail(p *process.Process) (*ProcessDetail, error) {
	name, err := p.Name()
	if err != nil {
		return nil, err
	}

	cpu, err := p.CPUPercent()
	if err != nil {
		cpu = 0
	}

	mem, err := p.MemoryPercent()
	if err != nil {
		mem = 0
	}

	status, err := p.Status()
	if err != nil || len(status) == 0 {
		status = []string{"unknown"}
	}

	createTime, err := p.CreateTime()
	if err != nil {
		createTime = 0
	}

	return &ProcessDetail{
		PID:        p.Pid,
		Name:       name,
		CPU:        cpu,
		Memory:     mem,
		Status:     status[0],
		CreateTime: createTime,
	}, nil
} 