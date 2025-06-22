package network

import (
	"github.com/shirou/gopsutil/v3/net"
)

// NetworkInfo 包含网络相关的所有信息
type NetworkInfo struct {
	Interfaces []net.InterfaceStat `json:"interfaces"`
	IOCounters map[string]net.IOCountersStat `json:"io_counters,omitempty"`
	Connections []net.ConnectionStat `json:"connections,omitempty"`
}

// GetNetworkInfo 获取网络信息
func GetNetworkInfo(interfaceName string) (*NetworkInfo, error) {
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

	// 获取网络连接信息
	connections, err := net.Connections("all")
	if err == nil {
		info.Connections = connections
	}

	return info, nil
} 