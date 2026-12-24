# mcp-system-monitor

透過 stdio 執行的 MCP（Model Context Protocol）伺服器，提供 CPU／記憶體／磁碟／網路／主機／程序資訊的唯讀系統監控工具（Go），另附一個本機 Flask 儀表板範例。

> English summary: A read-only system monitor in Go, exposing CPU, memory, disk, network, host, live per-process usage and listening ports as an MCP server over stdio, plus a local-only Flask dashboard example. Build from source; no prebuilt binaries are distributed.

## 功能
- `get_process_info`：現在最吃 CPU 或記憶體的程序，可用 `name` 篩選（`limit` 上限 200）。CPU 是取樣半秒的即時使用率，100 代表用滿一個核心。
- `get_listening_ports`：哪些連接埠被誰佔用，例如查「3000 被哪個程式開著」。
- `get_network_info`：網路介面與流量；`speed: true` 量目前每秒收送多少。連線清單可能很長，不需要時加 `connections: false`。
- `get_cpu_info`、`get_memory_info`、`get_disk_info`、`get_host_info`。
- 核心程式只讀取系統資訊，不執行 shell、不修改系統。

## 快速開始
需要 Go 1.25 以上。
```bash
cd CUP
go build -o mcp-monitor .
```
Windows（PowerShell）：
```powershell
cd CUP
go build -o mcp-monitor.exe .
```
接到 Claude Code：
```bash
claude mcp add system-monitor -- /完整路徑/CUP/mcp-monitor
```
其他 MCP 客戶端多半用這種設定，Windows 的路徑要寫成 `C:\\path\\to\\mcp-monitor.exe`：
```json
{
  "mcpServers": {
    "system-monitor": { "command": "/完整路徑/CUP/mcp-monitor" }
  }
}
```
舊版直接輸入一行 JSON 的用法（輸出 `tools:` 和 `result:`）已移除，更新後請重新編譯。

repo 不附預編譯 binary，避免供應鏈風險。`MCP/bin/check_system.ps1`／`.bat` 為 Windows 呼叫範例，不需系統管理員權限；要使用時把 `mcp-monitor.exe` 複製到 `MCP/bin/`，或用 `check_system.ps1 -Monitor 路徑` 指定。

## Web 儀表板（選用，本機限定）
```bash
cd MCP/web
pip install -r requirements.txt
python app.py   # 預設綁 127.0.0.1:5000、debug 關閉
```
需要 Python 3.11 以上，並先照上一節編譯。儀表板會依作業系統找 `mcp-monitor.exe`（Windows）或 `mcp-monitor`（Linux、macOS），先看 `MCP/bin/`，再看 `CUP/`；放在別處時用環境變數 `MCP_MONITOR_PATH` 指定完整路徑：
```bash
MCP_MONITOR_PATH=/path/to/mcp-monitor python app.py                  # Linux、macOS
$env:MCP_MONITOR_PATH = "C:\path\to\mcp-monitor.exe"; python app.py   # Windows PowerShell
```
找不到執行檔或收集失敗時，頁面會顯示錯誤，詳細原因寫在伺服器的終端機。

可用 `HOST`／`PORT` 環境變數調整；`FLASK_DEBUG=1` 才開 debug。**不要**把未加認證的儀表板公開到網際網路，它會回傳程序清單等主機資訊。

## 開發／測試
```bash
cd CUP && go vet ./... && go test ./...
cd MCP/web && python -m unittest    # 儀表板，會自行編譯 Go 程式
```

## 安全注意事項
見 [SECURITY.md](SECURITY.md)。舊版曾附預編譯 exe 且 web 範例綁 0.0.0.0 開 debug，皆已移除／修正；請勿使用舊版 binary。

## 授權
MIT，見 [LICENSE](LICENSE)。維護狀態：個人專案，盡力維護。
