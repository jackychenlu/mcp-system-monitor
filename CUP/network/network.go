package network

import (
	"time"

	"github.com/shirou/gopsutil/v3/net"
)

// speedInterval 是計算網路速度的取樣時間。
const speedInterval = time.Second

// Speed 是一個介面在取樣期間的速度。
type Speed struct {
	SentPerSec uint64 `json:"sent_bytes_per_sec"`
	RecvPerSec uint64 `json:"recv_bytes_per_sec"`
}

// NetworkInfo 包含网络相关的所有信息
type NetworkInfo struct {
	Interfaces []net.InterfaceStat `json:"interfaces"`
	IOCounters map[string]net.IOCountersStat `json:"io_counters,omitempty"`
	Speed map[string]Speed `json:"speed,omitempty"`
	Connections []net.ConnectionStat `json:"connections,omitempty"`
}

// GetNetworkInfo 获取网络信息。withSpeed 會多花 speedInterval 量速度。
func GetNetworkInfo(interfaceName string, withSpeed, withConnections bool) (*NetworkInfo, error) {
	info := &NetworkInfo{}

	// 获取网络接口信息
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}

	// 如果指定了接口名称，只返回该接口的信息
	if interfaceName != "" {
		for _, iface := range interfaces {
			if iface.Name == interfaceName {
				info.Interfaces = []net.InterfaceStat{iface}
				break
			}
		}
	} else {
		info.Interfaces = interfaces
	}

	// 获取IO统计信息
	ioCounters, err := net.IOCounters(true)
	if err == nil {
		info.IOCounters = make(map[string]net.IOCountersStat)
		for _, counter := range ioCounters {
			if interfaceName == "" || counter.Name == interfaceName {
				info.IOCounters[counter.Name] = counter
			}
		}
	}

	if withSpeed {
		before, startedAt := ioCounters, time.Now()
		if err != nil {
			return nil, err
		}
		time.Sleep(speedInterval)
		after, err := net.IOCounters(true)
		if err != nil {
			return nil, err
		}
		seconds := time.Since(startedAt).Seconds()
		info.Speed = map[string]Speed{}
		for _, a := range after {
			for _, b := range before {
				if a.Name == b.Name && (interfaceName == "" || a.Name == interfaceName) {
					info.Speed[a.Name] = Speed{
						SentPerSec: rate(b.BytesSent, a.BytesSent, seconds),
						RecvPerSec: rate(b.BytesRecv, a.BytesRecv, seconds),
					}
				}
			}
		}
	}

	if !withConnections {
		return info, nil
	}

	// 获取网络连接信息
	connections, err := net.Connections("all")
	if err == nil {
		info.Connections = connections
	}

	return info, nil
}

// rate 是每秒增加多少；介面重設後計數器會變小，當作 0。
func rate(before, after uint64, seconds float64) uint64 {
	if after < before {
		return 0
	}
	return uint64(float64(after-before) / seconds)
}
