package network

import (
	"sort"
	"syscall"

	"github.com/shirou/gopsutil/v3/net"
	"github.com/shirou/gopsutil/v3/process"
)

// Listener 是一個正在等連線的連接埠，和開啟它的程序。
type Listener struct {
	Protocol string `json:"protocol"` // tcp 或 udp
	Address  string `json:"address"`
	Port     uint32 `json:"port"`
	PID      int32  `json:"pid"` // 0 表示目前的使用者沒有權限看到是誰
	Process  string `json:"process"`
}

// ListenersInfo 是 GetListeners 的結果。
type ListenersInfo struct {
	Listeners []Listener `json:"listeners"`
}

// GetListeners 列出正在等連線的連接埠；port 不是 0 時只看那一個。
func GetListeners(port uint32) (*ListenersInfo, error) {
	connections, err := net.Connections("inet")
	if err != nil {
		return nil, err
	}

	names := map[int32]string{}
	seen := map[Listener]bool{}
	info := &ListenersInfo{Listeners: []Listener{}}
	for _, c := range connections {
		l := Listener{Protocol: "tcp", Address: c.Laddr.IP, Port: c.Laddr.Port, PID: c.Pid}
		if c.Type == syscall.SOCK_DGRAM {
			// UDP 沒有 LISTEN 狀態；有遠端位址的是正在跟別人講話的用戶端
			l.Protocol = "udp"
			if c.Raddr.Port != 0 {
				continue
			}
		} else if c.Status != "LISTEN" {
			continue
		}
		if l.Port == 0 || port != 0 && l.Port != port {
			continue
		}
		if l.PID > 0 {
			name, known := names[l.PID]
			if !known {
				if p, err := process.NewProcess(l.PID); err == nil {
					name, _ = p.Name()
				}
				names[l.PID] = name
			}
			l.Process = name
		}
		if !seen[l] {
			seen[l] = true
			info.Listeners = append(info.Listeners, l)
		}
	}
	sort.Slice(info.Listeners, func(i, j int) bool {
		a, b := info.Listeners[i], info.Listeners[j]
		if a.Port != b.Port {
			return a.Port < b.Port
		}
		if a.Protocol != b.Protocol {
			return a.Protocol < b.Protocol
		}
		if a.Address != b.Address {
			return a.Address < b.Address
		}
		return a.PID < b.PID
	})
	return info, nil
}
