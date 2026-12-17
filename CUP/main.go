package main

import (
	"encoding/json"
	"fmt"
	"os"

	"mcp-monitor/cpu"
	"mcp-monitor/disk"
	"mcp-monitor/host"
	"mcp-monitor/memory"
	"mcp-monitor/network"
	"mcp-monitor/process"
)

type Tool struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Parameters  map[string]interface{} `json:"parameters"`
}

type ToolCall struct {
	Name      string                 `json:"name"`
	Arguments map[string]interface{} `json:"arguments"`
}

type Response struct {
	Status  string      `json:"status"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

func main() {
	// 定义可用的工具
	tools := []Tool{
		{
			Name:        "get_cpu_info",
			Description: "Get CPU information and usage",
			Parameters: map[string]interface{}{
				"per_cpu": map[string]interface{}{
					"type":    "boolean",
					"default": false,
				},
			},
		},
		{
			Name:        "get_memory_info",
			Description: "Get system memory usage information",
			Parameters:  map[string]interface{}{},
		},
		{
			Name:        "get_disk_info",
			Description: "Get disk usage information",
			Parameters: map[string]interface{}{
				"path": map[string]interface{}{
					"type":    "string",
					"default": "/",
				},
				"all_partitions": map[string]interface{}{
					"type":    "boolean",
					"default": false,
				},
			},
		},
		{
			Name:        "get_network_info",
			Description: "Get network interface and traffic information",
			Parameters: map[string]interface{}{
				"interface": map[string]interface{}{
					"type":     "string",
					"optional": true,
				},
			},
		},
		{
			Name:        "get_host_info",
			Description: "Get host system information",
			Parameters:  map[string]interface{}{},
		},
		{
			Name:        "get_process_info",
			Description: "Get process information",
			Parameters: map[string]interface{}{
				"pid": map[string]interface{}{
					"type":     "number",
					"optional": true,
				},
				"limit": map[string]interface{}{
					"type":    "number",
					"default": 10,
				},
				"sort_by": map[string]interface{}{
					"type":    "string",
					"default": "cpu",
				},
			},
		},
	}

	// 将工具列表转换为JSON
	toolsJSON, err := json.Marshal(tools)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error marshaling tools: %v\n", err)
		os.Exit(1)
	}

	// 输出工具列表
	fmt.Printf("tools: %s\n", toolsJSON)

	// 读取标准输入
	decoder := json.NewDecoder(os.Stdin)
	for {
		var toolCall ToolCall
		if err := decoder.Decode(&toolCall); err != nil {
			break
		}

		// 处理工具调用
		result := handleToolCall(toolCall)
		response, _ := json.Marshal(result)
		fmt.Printf("result: %s\n", response)
	}
}

func handleToolCall(call ToolCall) Response {
	switch call.Name {
	case "get_cpu_info":
		perCPU, _ := call.Arguments["per_cpu"].(bool)
		info, err := cpu.GetCPUInfo(perCPU)
		if err != nil {
			return Response{Status: "error", Error: err.Error()}
		}
		return Response{Status: "success", Data: info}

	case "get_memory_info":
		info, err := memory.GetMemoryInfo()
		if err != nil {
			return Response{Status: "error", Error: err.Error()}
		}
		return Response{Status: "success", Data: info}

	case "get_disk_info":
		path, _ := call.Arguments["path"].(string)
		if path == "" {
			path = "/"
		}
		allPartitions, _ := call.Arguments["all_partitions"].(bool)
		info, err := disk.GetDiskInfo(path, allPartitions)
		if err != nil {
			return Response{Status: "error", Error: err.Error()}
		}
		return Response{Status: "success", Data: info}

	case "get_network_info":
		interfaceName, _ := call.Arguments["interface"].(string)
		info, err := network.GetNetworkInfo(interfaceName)
		if err != nil {
			return Response{Status: "error", Error: err.Error()}
		}
		return Response{Status: "success", Data: info}

	case "get_host_info":
		info, err := host.GetHostInfo()
		if err != nil {
			return Response{Status: "error", Error: err.Error()}
		}
		return Response{Status: "success", Data: info}

	case "get_process_info":
		var pid int32
		if pidFloat, ok := call.Arguments["pid"].(float64); ok {
			pid = int32(pidFloat)
		}
		limit := 10
		if limitFloat, ok := call.Arguments["limit"].(float64); ok {
			limit = int(limitFloat)
		}
		if limit < 1 {
			limit = 10
		}
		if limit > 200 {
			limit = 200
		}
		sortBy, _ := call.Arguments["sort_by"].(string)
		if sortBy == "" {
			sortBy = "cpu"
		}
		info, err := process.GetProcessInfo(pid, limit, sortBy)
		if err != nil {
			return Response{Status: "error", Error: err.Error()}
		}
		return Response{Status: "success", Data: info}

	default:
		return Response{Status: "error", Error: "unknown tool"}
	}
} 