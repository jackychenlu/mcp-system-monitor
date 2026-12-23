// mcp-monitor 是唯讀的系統監控 MCP 伺服器，透過 stdio 與 MCP 客戶端溝通。
package main

import (
	"context"
	"log"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"mcp-monitor/cpu"
	"mcp-monitor/disk"
	"mcp-monitor/host"
	"mcp-monitor/memory"
	"mcp-monitor/network"
	"mcp-monitor/process"
)

const (
	defaultProcessLimit = 10
	maxProcessLimit     = 200
)

type noArgs struct{}

type cpuArgs struct {
	PerCPU bool `json:"per_cpu,omitempty" jsonschema:"return usage for each logical CPU instead of the total (default false)"`
}

type diskArgs struct {
	Path          string `json:"path,omitempty" jsonschema:"path whose disk usage is reported (default /)"`
	AllPartitions bool   `json:"all_partitions,omitempty" jsonschema:"also list all partitions and I/O counters (default false)"`
}

type networkArgs struct {
	Interface string `json:"interface,omitempty" jsonschema:"only report this network interface (default all)"`
}

type processArgs struct {
	PID    int32  `json:"pid,omitempty" jsonschema:"only report the process with this ID"`
	Limit  int    `json:"limit,omitempty" jsonschema:"maximum number of processes to list (default 10, at most 200)"`
	SortBy string `json:"sort_by,omitempty" jsonschema:"cpu, memory, pid or name (default cpu)"`
}

func main() {
	// stdout 只能放 MCP 訊息，其他輸出一律走 stderr（log 的預設）。
	if err := newServer().Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}

func newServer() *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "mcp-system-monitor", Version: "1.0.0"}, nil)

	addTool(server, "get_cpu_info", "Get CPU information and usage", func(a cpuArgs) (any, error) {
		return cpu.GetCPUInfo(a.PerCPU)
	})
	addTool(server, "get_memory_info", "Get system memory usage information", func(noArgs) (any, error) {
		return memory.GetMemoryInfo()
	})
	addTool(server, "get_disk_info", "Get disk usage information", func(a diskArgs) (any, error) {
		if a.Path == "" {
			a.Path = "/"
		}
		return disk.GetDiskInfo(a.Path, a.AllPartitions)
	})
	addTool(server, "get_network_info", "Get network interface and traffic information", func(a networkArgs) (any, error) {
		return network.GetNetworkInfo(a.Interface)
	})
	addTool(server, "get_host_info", "Get host system information", func(noArgs) (any, error) {
		return host.GetHostInfo()
	})
	addTool(server, "get_process_info", "Get process information", func(a processArgs) (any, error) {
		if a.Limit < 1 {
			a.Limit = defaultProcessLimit
		}
		a.Limit = min(a.Limit, maxProcessLimit)
		if a.SortBy == "" {
			a.SortBy = "cpu"
		}
		return process.GetProcessInfo(a.PID, a.Limit, a.SortBy)
	})
	return server
}

// addTool 註冊一個唯讀工具；參數的 schema 由 In 的欄位產生。
func addTool[In any](server *mcp.Server, name, description string, collect func(In) (any, error)) {
	openWorld := false
	tool := &mcp.Tool{
		Name:        name,
		Description: description,
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &openWorld},
	}
	mcp.AddTool(server, tool, func(_ context.Context, _ *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
		data, err := collect(in)
		if err != nil {
			return nil, nil, err
		}
		return nil, data, nil
	})
}
