讓 AI agent 看得到這台電腦的狀況：誰在吃 CPU、哪個程式佔了連接埠。這是第一個附下載檔的版本。

English below.

## 要下載哪一個？

| 電腦 | 檔案 |
|---|---|
| Windows 10 以上，64 位元 | `mcp-system-monitor-windows-x64.zip` |
| Apple 晶片的 Mac，macOS 13 以上 | `mcp-system-monitor-macos-arm64.tar.gz` |
| Intel 處理器的 Mac，macOS 13 以上 | `mcp-system-monitor-macos-x64.tar.gz` |
| Linux，64 位元 Intel 或 AMD | `mcp-system-monitor-linux-x64.tar.gz` |

解壓縮後，把 `mcp-monitor` 接到 Claude Code 或其他 MCP 客戶端，步驟在 [README](https://github.com/jackychenlu/mcp-system-monitor#快速開始-)。不用另外安裝東西。它沒有自己的畫面，由 AI agent 啟動。

## 先知道這些

- 7 個工具都是**唯讀**，不執行 shell，也不修改系統。但 AI agent 會看到程序名稱、連接埠、網路位址和登入的使用者。
- 檔案**沒有簽章**，Windows 或 macOS 第一次打開時可能會警告，[處理方式在這裡](https://github.com/jackychenlu/mcp-system-monitor#-windows-或-macos-跳出警告)。
- 每個檔案都先在 GitHub 的伺服器上，用對應的系統呼叫過全部工具。
- Web 儀表板不在下載檔裡，要用的話請 clone 這個 repo。

---

Let an AI agent see how this computer is doing: what is using the CPU, and which program has taken a port. This is the first version with downloads.

Get the file for your computer from the table above (Windows, Mac with Apple silicon, Mac with an Intel processor, Linux), unpack it, and connect `mcp-monitor` to Claude Code or another MCP client. The steps are in the [README](https://github.com/jackychenlu/mcp-system-monitor/blob/main/README.en.md#quick-start-). Nothing else has to be installed. It has no window of its own. The AI agent starts it.

- All 7 tools are **read-only**. They run no shell and change nothing, but the AI agent does see process names, ports, network addresses and signed-in users.
- The files are **not signed**, so Windows or macOS may warn before the first start. [What to do then](https://github.com/jackychenlu/mcp-system-monitor/blob/main/README.en.md#-windows-or-macos-warns-about-the-download)
- Every tool in each file was called on its own system on GitHub's servers before this release was made.
- The web dashboard is not part of the download. Clone the repo to use it.
