package process

import (
	"sort"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v3/process"
)

// sampleInterval 是計算程序 CPU 使用率的取樣時間。
// 不能用 gopsutil 的 CPUPercent：那是程序啟動到現在的平均，
// 開了好幾天的程式就算正在吃滿 CPU，算出來也接近 0。
const sampleInterval = 500 * time.Millisecond

// ProcessInfo 包含进程相关的所有信息
type ProcessInfo struct {
	Processes []ProcessDetail `json:"processes"`
	Total     int             `json:"total"`
}

// ProcessDetail 包含单个进程的详细信息
type ProcessDetail struct {
	PID        int32   `json:"pid"`
	Name       string  `json:"name"`
	CPU        float64 `json:"cpu_percent"` // 取樣期間的使用率，100 = 用滿一個核心
	Memory     float32 `json:"memory_percent"`
	RSS        uint64  `json:"memory_bytes"`
	Status     string  `json:"status"`
	CreateTime int64   `json:"create_time"`
}

// Query 是要列出哪些程序。
type Query struct {
	PID    int32  // 只看這個程序；0 表示不限
	Name   string // 名稱包含這段文字（不分大小寫）；空字串表示不限
	Limit  int
	SortBy string // cpu、memory、pid 或 name；其他值當作 cpu
}

// candidate 是排序需要的資料；其餘欄位等選出要回傳的程序後才讀，避免逐一查詢全部程序。
type candidate struct {
	process *process.Process
	name    string
	cpu     float64
	rss     uint64

	cpuTime float64
	readAt  time.Time
	sampled bool
}

// GetProcessInfo 获取进程信息
func GetProcessInfo(q Query) (*ProcessInfo, error) {
	var processes []*process.Process
	if q.PID > 0 {
		p, err := process.NewProcess(q.PID)
		if err != nil {
			return nil, err
		}
		processes = []*process.Process{p}
	} else {
		all, err := process.Processes()
		if err != nil {
			return nil, err
		}
		processes = all
	}

	filter := strings.ToLower(q.Name)
	candidates := make([]*candidate, 0, len(processes))
	for _, p := range processes {
		name, err := p.Name()
		if err != nil {
			if q.PID > 0 {
				return nil, err
			}
			continue
		}
		if strings.Contains(strings.ToLower(name), filter) {
			c := &candidate{process: p, name: name}
			if m, err := p.MemoryInfo(); err == nil && m != nil {
				c.rss = m.RSS
			}
			candidates = append(candidates, c)
		}
	}
	total := len(candidates)
	if q.PID == 0 && filter == "" {
		total = len(processes)
	}

	// 只有依 CPU 排序時才需要先量全部；否則量要回傳的那幾個就好。
	switch q.SortBy {
	case "memory", "pid", "name":
		candidates = top(candidates, q)
		measureCPU(candidates)
	default:
		measureCPU(candidates)
		candidates = top(candidates, q)
	}

	info := &ProcessInfo{Processes: make([]ProcessDetail, 0, len(candidates)), Total: total}
	for _, c := range candidates {
		info.Processes = append(info.Processes, c.detail())
	}
	return info, nil
}

// measureCPU 間隔 sampleInterval 讀兩次 CPU 時間，算出這段期間的使用率。
// 讀不到（沒有權限或已經結束）的程序維持 0。
func measureCPU(candidates []*candidate) {
	for _, c := range candidates {
		if t, err := c.process.Times(); err == nil {
			c.cpuTime, c.readAt, c.sampled = t.User+t.System, time.Now(), true
		}
	}
	time.Sleep(sampleInterval)
	for _, c := range candidates {
		if !c.sampled {
			continue
		}
		t, err := c.process.Times()
		if err != nil {
			continue
		}
		// 程序多的時候讀一輪也要時間，所以各自用實際經過的時間計算
		if used := t.User + t.System - c.cpuTime; used > 0 {
			c.cpu = 100 * used / time.Since(c.readAt).Seconds()
		}
	}
}

// top 依指定欄位排序，取前 q.Limit 個；相同時依 PID，結果才固定。
func top(candidates []*candidate, q Query) []*candidate {
	sort.Slice(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		switch q.SortBy {
		case "pid":
		case "memory":
			if a.rss != b.rss {
				return a.rss > b.rss
			}
		case "name":
			if x, y := strings.ToLower(a.name), strings.ToLower(b.name); x != y {
				return x < y
			}
		default:
			if a.cpu != b.cpu {
				return a.cpu > b.cpu
			}
		}
		return a.process.Pid < b.process.Pid
	})
	if q.Limit > 0 && q.Limit < len(candidates) {
		candidates = candidates[:q.Limit]
	}
	return candidates
}

func (c *candidate) detail() ProcessDetail {
	d := ProcessDetail{PID: c.process.Pid, Name: c.name, CPU: c.cpu, RSS: c.rss, Status: "unknown"}
	if percent, err := c.process.MemoryPercent(); err == nil {
		d.Memory = percent
	}
	if status, err := c.process.Status(); err == nil && len(status) > 0 {
		d.Status = status[0]
	}
	if created, err := c.process.CreateTime(); err == nil {
		d.CreateTime = created
	}
	return d
}
