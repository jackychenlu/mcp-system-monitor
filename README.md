<div align="center">

<h1>mcp-system-monitor 🖥️</h1>

<p align="center">
  <img src="https://img.shields.io/badge/go-1.25%2B-00add8?style=for-the-badge" alt="go: 1.25+">
  <img src="https://img.shields.io/badge/mcp-stdio-6f42c1?style=for-the-badge" alt="mcp: stdio">
  <img src="https://img.shields.io/badge/%E5%B7%A5%E5%85%B7-7%20%E5%80%8B%EF%BC%8C%E5%85%A8%E9%83%A8%E5%94%AF%E8%AE%80-2c7a4b?style=for-the-badge" alt="工具: 7 個，全部唯讀">
  <img src="https://img.shields.io/badge/%E6%8E%88%E6%AC%8A-MIT-30363d?style=for-the-badge" alt="授權: MIT">
</p>

<h3><a href="README.en.md">English</a> | 繁體中文</h3>

讓 AI agent 看得到這台電腦的狀況：<b>誰在吃 CPU、哪個程式佔了連接埠</b>。

<br>

![本機儀表板：CPU 和記憶體使用率的折線圖](docs/images/dashboard.png)

</div>

用 Go 寫的 MCP（Model Context Protocol）伺服器，透過 stdio 執行，提供 CPU、記憶體、磁碟、網路、主機和程序資訊。另附一個本機 Flask 儀表板範例，就是上面那張圖（介面文字目前是簡體中文）。

## 功能特色 🎯

- [x] **唯讀**：只讀取系統資訊，不執行 shell、不修改系統
- [x] **即時的程序排行**：取樣半秒，不是開機以來的平均
- [x] **查連接埠**：3000 被哪個程式開著，一問就知道
- [x] **現在的網速**，不只是累計流量
- [x] **Windows、macOS、Linux** 都有下載檔，不用另外安裝東西
- [x] **本機儀表板**，預設只有這台電腦連得到

| 工具 | 給你什麼 |
| :-- | :-- |
| `get_process_info` | 現在最吃 CPU 或記憶體的程序，可用 `name` 篩選（`limit` 上限 200）。100 代表用滿一個核心 |
| `get_listening_ports` | 哪些連接埠被誰佔用 |
| `get_network_info` | 網路介面與流量；`speed: true` 量目前每秒收送多少。連線清單可能很長，不需要時加 `connections: false` |
| `get_cpu_info`、`get_memory_info` | CPU 和記憶體的使用率 |
| `get_disk_info`、`get_host_info` | 磁碟空間和主機資訊 |

## 環境需求 📦

| 需要 | 用途 |
| :-- | :-- |
| Windows 10 以上、macOS 13 以上，或 Linux | 執行伺服器 |
| Claude Code 或其他 MCP 客戶端 | 使用這些工具 |
| Python 3.11 以上 | 只有儀表板需要 |
| Go 1.25 以上 | 只有自己編譯時需要 |

## 快速開始 🚀

**1. 下載**

到[最新的 release](https://github.com/jackychenlu/mcp-system-monitor/releases/latest) 下載適合你電腦的檔案，解壓縮到固定的位置：

| 電腦 | 檔案 |
| :-- | :-- |
| Windows 64 位元 | `mcp-system-monitor-windows-x64.zip` |
| Apple 晶片的 Mac | `mcp-system-monitor-macos-arm64.tar.gz` |
| Intel 處理器的 Mac | `mcp-system-monitor-macos-x64.tar.gz` |
| Linux，64 位元 Intel 或 AMD | `mcp-system-monitor-linux-x64.tar.gz` |

在 macOS 和 Linux 上，用終端機下載最省事，macOS 也不會跳出警告。這裡以 Apple 晶片的 Mac 為例：

```bash
mkdir -p ~/mcp-system-monitor && cd ~/mcp-system-monitor
curl -LO https://github.com/jackychenlu/mcp-system-monitor/releases/latest/download/mcp-system-monitor-macos-arm64.tar.gz
tar -xzf mcp-system-monitor-macos-arm64.tar.gz
```

如果系統跳出警告，請看[常見問題](#-windows-或-macos-跳出警告)。想自己編譯，請看[從原始碼編譯](#從原始碼編譯-)。

**2. 接到 Claude Code**

```bash
claude mcp add system-monitor -- /完整路徑/mcp-monitor        # Windows 是 mcp-monitor.exe
```

`mcp-monitor` 沒有自己的畫面，由 AI agent 啟動。直接點兩下只會看到一個空的視窗，關掉就好。

**3. 問問看**，例如「現在什麼程式最吃記憶體？」或「3000 被誰佔用？」

其他 MCP 客戶端多半用這種設定，Windows 的路徑要寫成 `C:\\path\\to\\mcp-monitor.exe`：

```json
{
  "mcpServers": {
    "system-monitor": { "command": "/完整路徑/mcp-monitor" }
  }
}
```

## 從原始碼編譯 🔨

```bash
git clone https://github.com/jackychenlu/mcp-system-monitor.git
cd mcp-system-monitor/CUP
go build -o mcp-monitor .        # Windows 用 go build -o mcp-monitor.exe .
```

## 運作方式 🧭

```mermaid
flowchart LR
    A["AI agent"] <-->|"MCP over stdio"| M["mcp-monitor<br>Go，唯讀"]
    B["瀏覽器<br>127.0.0.1:5000"] <--> F["Flask 儀表板<br>選用"]
    F <-->|"啟動並詢問"| M
    M --> S["作業系統<br>CPU、記憶體、磁碟、<br>網路、程序"]
```

## Web 儀表板（選用，本機限定） 📊

儀表板不在下載檔裡，要先 clone 這個 repo。從 repo 根目錄開始：

```bash
cd MCP/web
pip install -r requirements.txt
python app.py   # 預設綁 127.0.0.1:5000、debug 關閉
```

把下載或編譯好的執行檔放進 `MCP/bin/`。儀表板會依作業系統找 `mcp-monitor.exe`（Windows）或 `mcp-monitor`（Linux、macOS），先看 `MCP/bin/`，再看 `CUP/`；放在別處時用環境變數 `MCP_MONITOR_PATH` 指定完整路徑：

```bash
MCP_MONITOR_PATH=/path/to/mcp-monitor python app.py                  # Linux、macOS
$env:MCP_MONITOR_PATH = "C:\path\to\mcp-monitor.exe"; python app.py   # Windows PowerShell
```

| 環境變數 | 用途 |
| :-- | :-- |
| `HOST`、`PORT` | 改綁定的位址和連接埠 |
| `FLASK_DEBUG=1` | 開啟 debug |
| `MCP_MONITOR_PATH` | 執行檔的完整路徑 |

> [!CAUTION]
> **不要**把未加認證的儀表板公開到網際網路，它會回傳程序清單等主機資訊。

頁面的樣式和圖表程式從外部 CDN 載入，沒有網路時圖表不會出現。

## 專案結構 📁

| 位置 | 內容 |
| :-- | :-- |
| `CUP/` | Go 寫的 MCP 伺服器 |
| `MCP/web/` | Flask 儀表板 |
| `MCP/bin/` | Windows 的呼叫範例 `check_system.ps1`／`.bat`，不需系統管理員權限。使用時把 `mcp-monitor.exe` 複製進來，或用 `check_system.ps1 -Monitor 路徑` 指定 |

為了避免供應鏈風險，repo 裡不放預編譯 binary。release 的下載檔由 GitHub Actions 直接從標籤那一版的原始碼編譯，過程公開，並附上 SHA-256 檢查碼。

## 常見問題 🤔

### ❓ 儀表板顯示錯誤，沒有資料

多半是找不到執行檔。把它放進 `MCP/bin/`，或設定 `MCP_MONITOR_PATH`。詳細原因寫在伺服器的終端機。

### ❓ Windows 或 macOS 跳出警告

下載檔沒有用付費憑證簽章，所以系統不知道是誰做的。release 裡的 `SHA256SUMS.txt` 列出每個檔案的檢查碼。

- **Windows：** 按 **其他資訊**，再按 **仍要執行**。如果開著[智慧型應用程式控制](https://support.microsoft.com/windows/smart-app-control-faq-285ea03d-fa88-4d56-882e-6698afdb7003)，Windows 會擋下沒有簽章的程式，也不能只放行其中一個。
- **macOS：** 用瀏覽器下載的檔案才會這樣，照上面用 `curl` 下載就不會。先試著打開一次，再到 **系統設定 > 隱私權與安全性** 按 **強制打開**。

### ❓ CPU 使用率超過 100

100 代表用滿一個核心，用到兩個核心就是 200。

### ❓ 舊版的一行 JSON 用法不能用了

直接輸入一行 JSON、輸出 `tools:` 和 `result:` 的用法已移除，請改用上面的 MCP 設定。

## 開發 🛠️

```bash
(cd CUP && go vet ./... && go test ./...)
(cd MCP/web && python -m unittest)    # 儀表板，會自行編譯 Go 程式
```

## 安全注意事項 🔒

見 [SECURITY.md](SECURITY.md)。舊版曾附預編譯 exe 且 web 範例綁 0.0.0.0 開 debug，皆已移除／修正；請勿使用舊版 binary，只從 [Releases](https://github.com/jackychenlu/mcp-system-monitor/releases) 下載。

## 授權 📝

MIT，見 [LICENSE](LICENSE)。維護狀態：個人專案，盡力維護。
