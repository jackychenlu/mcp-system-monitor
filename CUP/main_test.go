package main

import (
	"context"
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"mcp-monitor/cpu"
	"mcp-monitor/disk"
	"mcp-monitor/host"
	"mcp-monitor/memory"
	"mcp-monitor/network"
	"mcp-monitor/process"
)

const (
	runServerEnv = "MCP_MONITOR_TEST_RUN_SERVER"
	runBusyEnv   = "MCP_MONITOR_TEST_RUN_BUSY"
	// 設成執行檔的路徑時，改測那個檔案，例如 release 的下載檔。
	binaryEnv = "MCP_MONITOR_TEST_BINARY"
)

// TestMain 讓測試程式也能當伺服器執行，這樣測試走的是真正的 stdio。
func TestMain(m *testing.M) {
	if os.Getenv(runServerEnv) == "1" {
		main()
		return
	}
	if os.Getenv(runBusyEnv) == "1" {
		// 先閒著，讓「啟動到現在的平均」明顯低於現在的用量
		time.Sleep(2 * time.Second)
		os.Stdout.WriteString("busy\n")
		for start := time.Now(); time.Since(start) < time.Minute; {
		}
		return
	}
	os.Exit(m.Run())
}

type args = map[string]any

func connect(t *testing.T) *mcp.ClientSession {
	t.Helper()
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), runServerEnv+"=1")
	if binary := os.Getenv(binaryEnv); binary != "" {
		cmd = exec.Command(binary)
	}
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
	want := []string{"get_cpu_info", "get_disk_info", "get_host_info", "get_listening_ports", "get_memory_info", "get_network_info", "get_process_info"}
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

// 程序的 CPU 使用率要反映現在，不是啟動到現在的平均。
func TestProcessCPUIsCurrent(t *testing.T) {
	busy := exec.Command(os.Args[0])
	busy.Env = append(os.Environ(), runBusyEnv+"=1")
	out, err := busy.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := busy.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		busy.Process.Kill()
		busy.Wait()
	}()
	if _, err := out.Read(make([]byte, 16)); err != nil {
		t.Fatal(err)
	}

	session := connect(t)
	pid := int32(busy.Process.Pid)
	// 已經閒了 2 秒，平均值在第一次取樣時頂多三成
	one := call[process.ProcessInfo](t, session, "get_process_info", args{"pid": pid})
	if len(one.Processes) != 1 || one.Processes[0].CPU < 50 {
		t.Errorf("busy process: %+v", one.Processes)
	}
	if one.Processes[0].RSS == 0 {
		t.Error("memory_bytes is 0")
	}
	list := call[process.ProcessInfo](t, session, "get_process_info", args{"limit": 200})
	if !slices.ContainsFunc(list.Processes, func(p process.ProcessDetail) bool { return p.PID == pid && p.CPU > 20 }) {
		t.Errorf("busy process missing from the CPU list")
	}
	if !slices.IsSortedFunc(list.Processes, func(a, b process.ProcessDetail) int {
		return int(b.CPU*1000) - int(a.CPU*1000)
	}) {
		t.Error("not sorted by cpu")
	}
}

func TestProcessNameFilter(t *testing.T) {
	session := connect(t)
	self := call[process.ProcessInfo](t, session, "get_process_info", args{"pid": os.Getpid()}).Processes[0]
	part := strings.ToUpper(self.Name[:min(6, len(self.Name))])
	info := call[process.ProcessInfo](t, session, "get_process_info", args{"name": part, "sort_by": "name", "limit": 200})
	if !slices.ContainsFunc(info.Processes, func(p process.ProcessDetail) bool { return p.PID == self.PID }) {
		t.Errorf("%q does not find this test", part)
	}
	for _, p := range info.Processes {
		if !strings.Contains(strings.ToUpper(p.Name), part) {
			t.Errorf("%q does not match %q", p.Name, part)
		}
	}
	none := call[process.ProcessInfo](t, session, "get_process_info", args{"name": "no such process"})
	if none.Processes == nil || len(none.Processes) != 0 || none.Total != 0 {
		t.Errorf("got %+v", none)
	}
}

func TestNetworkOptions(t *testing.T) {
	info := call[network.NetworkInfo](t, connect(t), "get_network_info", args{"speed": true, "connections": false})
	if info.Connections != nil {
		t.Error("connections were not left out")
	}
	if len(info.Speed) == 0 {
		t.Error("no speed")
	}
}

func TestListeningPorts(t *testing.T) {
	tcp, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer tcp.Close()
	udp, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer udp.Close()

	session := connect(t)
	check := func(protocol string, port int) {
		t.Helper()
		info := call[network.ListenersInfo](t, session, "get_listening_ports", args{"port": port})
		if !slices.ContainsFunc(info.Listeners, func(l network.Listener) bool {
			return l.Protocol == protocol && l.PID == int32(os.Getpid()) && l.Process != "" && l.Address == "127.0.0.1"
		}) {
			t.Errorf("%s %d: got %+v", protocol, port, info.Listeners)
		}
		for _, l := range info.Listeners {
			if int(l.Port) != port {
				t.Errorf("asked for %d, got %+v", port, l)
			}
		}
	}
	check("tcp", tcp.Addr().(*net.TCPAddr).Port)
	check("udp", udp.LocalAddr().(*net.UDPAddr).Port)

	port := tcp.Addr().(*net.TCPAddr).Port
	tcp.Close()
	if info := call[network.ListenersInfo](t, session, "get_listening_ports", args{"port": port}); info.Listeners == nil || len(info.Listeners) != 0 {
		t.Errorf("closed port: got %+v", info.Listeners)
	}
}
