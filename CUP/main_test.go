package main

import (
	"os"
	"testing"

	"mcp-monitor/cpu"
	"mcp-monitor/disk"
	"mcp-monitor/host"
	"mcp-monitor/memory"
	"mcp-monitor/network"
	"mcp-monitor/process"
)

type args = map[string]interface{}

// call 呼叫工具並取出指定型別的資料，失敗就結束測試。
func call[T any](t *testing.T, name string, arguments args) T {
	t.Helper()
	resp := handleToolCall(ToolCall{Name: name, Arguments: arguments})
	if resp.Status != "success" {
		t.Fatalf("%s: expected success, got %q (%s)", name, resp.Status, resp.Error)
	}
	data, ok := resp.Data.(T)
	if !ok {
		t.Fatalf("%s: unexpected data type %T", name, resp.Data)
	}
	return data
}

func TestHandleToolCallUnknown(t *testing.T) {
	resp := handleToolCall(ToolCall{Name: "nope", Arguments: args{}})
	if resp.Status != "error" {
		t.Fatalf("expected error, got %q", resp.Status)
	}
}

func TestCPU(t *testing.T) {
	info := call[*cpu.CPUInfo](t, "get_cpu_info", args{})
	if info.Count < 1 {
		t.Errorf("count = %d", info.Count)
	}
	if info.Percent < 0 || info.Percent > 100 {
		t.Errorf("percent = %v", info.Percent)
	}
	if info.PerCPU != nil {
		t.Errorf("per_cpu should be omitted by default, got %v", info.PerCPU)
	}
}

func TestCPUPerCore(t *testing.T) {
	info := call[*cpu.CPUInfo](t, "get_cpu_info", args{"per_cpu": true})
	if len(info.PerCPU) == 0 {
		t.Error("per_cpu is empty")
	}
}

func TestMemory(t *testing.T) {
	info := call[*memory.MemoryInfo](t, "get_memory_info", args{})
	if info.VirtualMemory.Total == 0 || info.VirtualMemory.Used > info.VirtualMemory.Total {
		t.Errorf("virtual memory = %+v", info.VirtualMemory)
	}
}

func TestDiskPath(t *testing.T) {
	dir := t.TempDir()
	info := call[*disk.DiskInfo](t, "get_disk_info", args{"path": dir})
	if info.Usage.Path != dir || info.Usage.Total == 0 {
		t.Errorf("usage = %+v", info.Usage)
	}
	if info.Partitions != nil {
		t.Errorf("partitions should be omitted by default")
	}
}

func TestDiskMissingPath(t *testing.T) {
	missing := t.TempDir() + string(os.PathSeparator) + "missing"
	resp := handleToolCall(ToolCall{Name: "get_disk_info", Arguments: args{"path": missing}})
	if resp.Status != "error" || resp.Error == "" {
		t.Errorf("expected an error with a message, got %+v", resp)
	}
}

func TestNetwork(t *testing.T) {
	all := call[*network.NetworkInfo](t, "get_network_info", args{})
	if len(all.Interfaces) == 0 {
		t.Fatal("no interfaces")
	}

	name := all.Interfaces[0].Name
	one := call[*network.NetworkInfo](t, "get_network_info", args{"interface": name})
	if len(one.Interfaces) != 1 || one.Interfaces[0].Name != name {
		t.Errorf("interface %q: got %+v", name, one.Interfaces)
	}
}

func TestHost(t *testing.T) {
	info := call[*host.HostInfo](t, "get_host_info", args{})
	if info.Info.OS == "" || info.Info.BootTime == 0 {
		t.Errorf("host = %+v", info.Info)
	}
}

func TestProcessByPID(t *testing.T) {
	pid := os.Getpid()
	info := call[*process.ProcessInfo](t, "get_process_info", args{"pid": float64(pid)})
	if len(info.Processes) != 1 || info.Processes[0].PID != int32(pid) {
		t.Errorf("processes = %+v", info.Processes)
	}
}

func TestProcessLimitAndSort(t *testing.T) {
	info := call[*process.ProcessInfo](t, "get_process_info", args{"limit": 2.0, "sort_by": "pid"})
	if n := len(info.Processes); n < 1 || n > 2 {
		t.Fatalf("got %d processes, limit 2", n)
	}
	if info.Total < len(info.Processes) {
		t.Errorf("total = %d, listed %d", info.Total, len(info.Processes))
	}
	for i := 1; i < len(info.Processes); i++ {
		if info.Processes[i-1].PID > info.Processes[i].PID {
			t.Errorf("not sorted by pid: %+v", info.Processes)
		}
	}
}
