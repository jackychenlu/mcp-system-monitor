# mcp-monitor

這個資料夾是 MCP 伺服器的 Go 程式碼。編譯方式和客戶端設定寫在[根目錄的 README](../README.md)。

`main.go` 註冊 7 個唯讀工具：

| 工具 | 程式碼 | 選填參數 | 回傳內容 |
|---|---|---|---|
| `get_cpu_info` | `cpu/` | `per_cpu` | 取樣 200 毫秒的使用率、邏輯核心數、處理器型號 |
| `get_memory_info` | `memory/` | 無 | 實體記憶體與 swap |
| `get_disk_info` | `disk/` | `path`、`all_partitions` | 指定路徑的用量；`all_partitions` 會加上分割區與讀寫統計 |
| `get_network_info` | `network/network.go` | `interface`、`speed`、`connections` | 網路介面、流量、連線；`speed` 會取樣 1 秒量目前速度，`connections: false` 省略連線清單 |
| `get_listening_ports` | `network/ports.go` | `port` | 正在等連線的 TCP／UDP 連接埠與開啟它的程序；沒有權限看到程序時 `pid` 是 0 |
| `get_host_info` | `host/` | 無 | 作業系統、開機時間、登入的使用者、溫度感測器 |
| `get_process_info` | `process/` | `pid`、`name`、`limit`、`sort_by` | 程序清單，預設列出 CPU 用量最高的 10 個；CPU 取樣 500 毫秒，100 代表用滿一個核心 |

使用者、溫度、流量和連線讀不到時（例如權限不足）會省略，不算錯誤。`limit` 最多 200；`sort_by` 可用 `cpu`、`memory`、`pid`、`name`。

測試會啟動真正的伺服器，透過 stdio 呼叫每個工具：

```bash
go test ./...
```

## 授權

MIT，見[根目錄的 LICENSE](../LICENSE)。
