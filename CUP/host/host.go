package host

import (
	"github.com/shirou/gopsutil/v3/host"
)

// HostInfo 包含主机相关的所有信息
type HostInfo struct {
	Info      *host.InfoStat `json:"info"`
	Users     []host.UserStat `json:"users,omitempty"`
	Temperature []host.TemperatureStat `json:"temperature,omitempty"`
}

// GetHostInfo 获取主机信息
func GetHostInfo() (*HostInfo, error) {
	info := &HostInfo{}

	// 获取主机基本信息
	hostInfo, err := host.Info()
	if err != nil {
		return nil, err
	}
	info.Info = hostInfo

	// 获取用户信息
	users, err := host.Users()
	if err == nil {
		info.Users = users
	}

	// 获取温度信息（如果支持）
	temperatures, err := host.SensorsTemperatures()
	if err == nil {
		info.Temperature = temperatures
	}

	return info, nil
} 