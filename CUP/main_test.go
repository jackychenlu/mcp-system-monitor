package main

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"slices"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"mcp-monitor/cpu"
	"mcp-monitor/disk"
	"mcp-monitor/host"
	"mcp-monitor/memory"
	"mcp-monitor/network"
	"mcp-monitor/process"
)

const runServerEnv = "MCP_MONITOR_TEST_RUN_SERVER"

// TestMain 讓測試程式也能當伺服器執行，這樣測試走的是真正的 stdio。
func TestMain(m *testing.M) {
	if os.Getenv(runServerEnv) == "1" {
		main()
		return
	}
	os.Exit(m.Run())
}

type args = map[string]any

func connect(t *testing.T) *mcp.ClientSession {
	t.Helper()
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), runServerEnv+"=1")
	cmd.Stderr = os.Stderr
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, nil)
	session, err := client.Connect(context.Background(), &mcp.CommandTransport{Command: cmd}, nil)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() {
		if err := session.Close(); err != nil {
			t.Errorf("close: %v", err)
		}
	})
	return session
}

func callRaw(t *testing.T, session *mcp.ClientSession, name string, arguments args) *mcp.CallToolResult {
	t.Helper()
	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: arguments})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return result
}

func text(t *testing.T, result *mcp.CallToolResult) string {
	t.Helper()
	if len(result.Content) != 1 {
		t.Fatalf("got %d content blocks, want 1", len(result.Content))
	}
	content, ok := result.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("unexpected content %T", result.Content[0])
	}
	return content.Text
}

// call 呼叫工具並解出資料，工具回報錯誤就結束測試。
func call[T any](t *testing.T, session *mcp.ClientSession, name string, arguments args) T {
	t.Helper()
	result := callRaw(t, session, name, arguments)
	if result.IsError {
		t.Fatalf("%s: %s", name, text(t, result))
	}
	if result.StructuredContent == nil {
		t.Errorf("%s: no structured content", name)
	}
	var data T
	if err := json.Unmarshal([]byte(text(t, result)), &data); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return data
}

func TestListTools(t *testing.T) {
	result, err := connect(t).ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range result.Tools {
		names = append(names, tool.Name)
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Errorf("%s is not marked read-only", tool.Name)
		}
	}
	slices.Sort(names)
	want := []string{"get_cpu_info", "get_disk_info", "get_host_info", "get_memory_info", "get_network_info", "get_process_info"}
	if !slices.Equal(names, want) {
		t.Errorf("tools = %v, want %v", names, want)
	}
}

func TestUnknownTool(t *testing.T) {
	if _, err := connect(t).CallTool(context.Background(), &mcp.CallToolParams{Name: "nope"}); err == nil {
		t.Error("expected an error")
	}
}

func TestCPU(t *testing.T) {
	session := connect(t)
	info := call[cpu.CPUInfo](t, session, "get_cpu_info", nil)
	if info.Count < 1 {
		t.Errorf("count = %d", info.Count)
	}
	if info.Percent < 0 || info.Percent > 100 {
		t.Errorf("percent = %v", info.Percent)
	}
	if info.PerCPU != nil {
		t.Errorf("per_cpu should be omitted by default, got %v", info.PerCPU)
	}

	if info := call[cpu.CPUInfo](t, session, "get_cpu_info", args{"per_cpu": true}); len(info.PerCPU) == 0 {
		t.Error("per_cpu is empty")
	}
}

func TestMemory(t *testing.T) {
	info := call[memory.MemoryInfo](t, connect(t), "get_memory_info", nil)
	if info.VirtualMemory.Total == 0 || info.VirtualMemory.Used > info.VirtualMemory.Total {
		t.Errorf("virtual memory = %+v", info.VirtualMemory)
	}
}

func TestDisk(t *testing.T) {
	session := connect(t)
	if info := call[disk.DiskInfo](t, session, "get_disk_info", nil); info.Usage.Total == 0 {
		t.Errorf("default path: usage = %+v", info.Usage)
	}

	dir := t.TempDir()
	info := call[disk.DiskInfo](t, session, "get_disk_info", args{"path": dir})
	if info.Usage.Path != dir || info.Usage.Total == 0 {
		t.Errorf("usage = %+v", info.Usage)
	}
	if info.Partitions != nil {
		t.Errorf("partitions should be omitted by default")
	}

	missing := dir + string(os.PathSeparator) + "missing"
	result := callRaw(t, session, "get_disk_info", args{"path": missing})
	if !result.IsError || text(t, result) == "" {
		t.Errorf("missing path: expected a tool error with a message, got %+v", result)
	}
}

func TestNetwork(t *testing.T) {
	session := connect(t)
	all := call[network.NetworkInfo](t, session, "get_network_info", nil)
	if len(all.Interfaces) == 0 {
		t.Fatal("no interfaces")
	}

	name := all.Interfaces[0].Name
	one := call[network.NetworkInfo](t, session, "get_network_info", args{"interface": name})
	if len(one.Interfaces) != 1 || one.Interfaces[0].Name != name {
		t.Errorf("interface %q: got %+v", name, one.Interfaces)
	}
}

func TestHost(t *testing.T) {
	info := call[host.HostInfo](t, connect(t), "get_host_info", nil)
	if info.Info.OS == "" || info.Info.BootTime == 0 {
		t.Errorf("host = %+v", info.Info)
	}
}

func TestProcess(t *testing.T) {
	session := connect(t)
	pid := int32(os.Getpid())
	one := call[process.ProcessInfo](t, session, "get_process_info", args{"pid": pid})
	if len(one.Processes) != 1 || one.Processes[0].PID != pid {
		t.Errorf("processes = %+v", one.Processes)
	}

	info := call[process.ProcessInfo](t, session, "get_process_info", args{"limit": 2, "sort_by": "pid"})
	if n := len(info.Processes); n < 1 || n > 2 {
		t.Fatalf("got %d processes, limit 2", n)
	}
	if info.Total < len(info.Processes) {
		t.Errorf("total = %d, listed %d", info.Total, len(info.Processes))
	}
	if !slices.IsSortedFunc(info.Processes, func(a, b process.ProcessDetail) int { return int(a.PID) - int(b.PID) }) {
		t.Errorf("not sorted by pid: %+v", info.Processes)
	}
}
