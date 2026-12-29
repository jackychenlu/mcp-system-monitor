<div align="center">

<h1>mcp-system-monitor 🖥️</h1>

<p align="center">
  <img src="https://img.shields.io/badge/go-1.25%2B-00add8?style=for-the-badge" alt="go: 1.25+">
  <img src="https://img.shields.io/badge/mcp-stdio-6f42c1?style=for-the-badge" alt="mcp: stdio">
  <img src="https://img.shields.io/badge/tools-7%2C%20all%20read--only-2c7a4b?style=for-the-badge" alt="tools: 7, all read-only">
  <img src="https://img.shields.io/badge/license-MIT-30363d?style=for-the-badge" alt="license: MIT">
</p>

<h3>English | <a href="README.md">繁體中文</a></h3>

Let an AI agent see how this computer is doing: <b>what is using the CPU, and which program has taken a port</b>.

<br>

![The local dashboard: line charts of CPU usage and memory usage](docs/images/dashboard.png)

</div>

An MCP (Model Context Protocol) server written in Go. It runs over stdio and reports on CPU, memory, disks, network, host and processes. It also comes with a sample Flask dashboard for your own machine, shown above. The dashboard's text is currently in Simplified Chinese: CPU 使用率 is CPU usage, and 内存使用率 is memory usage.

## Features 🎯

- [x] **Read-only**: it only reads system information. It runs no shell and changes nothing
- [x] **Live process ranking**: sampled over half a second, not averaged since startup
- [x] **Port lookup**: ask which program has port 3000 open, and you know
- [x] **Current network speed**, not just total traffic
- [x] **Windows, macOS and Linux**, all built from source. No executables are included
- [x] **Local dashboard** that only this computer can reach by default

| Tool | What it gives you |
| :-- | :-- |
| `get_process_info` | The processes using the most CPU or memory right now. Filter with `name` (`limit` goes up to 200). 100 means one full core |
| `get_listening_ports` | Which program is using which port |
| `get_network_info` | Network interfaces and traffic. `speed: true` measures how much is sent and received per second right now. The connection list can be long, so add `connections: false` when you don't need it |
| `get_cpu_info`, `get_memory_info` | CPU and memory usage |
| `get_disk_info`, `get_host_info` | Disk space and host information |

## Requirements 📦

| You need | What for |
| :-- | :-- |
| Go 1.25 or later | Building the server |
| Claude Code or another MCP client | Using the tools |
| Python 3.11 or later | Only for the dashboard |

## Quick start 🚀

**1. Build it**

```bash
git clone https://github.com/jackychenlu/mcp-system-monitor.git
cd mcp-system-monitor/CUP
go build -o mcp-monitor .        # on Windows: go build -o mcp-monitor.exe .
```

**2. Connect it to Claude Code**

```bash
claude mcp add system-monitor -- /full/path/to/CUP/mcp-monitor
```

**3. Ask something**, such as "What is using the most memory right now?" or "What is using port 3000?"

Most other MCP clients use a config like this. On Windows, write the path as `C:\\path\\to\\mcp-monitor.exe`:

```json
{
  "mcpServers": {
    "system-monitor": { "command": "/full/path/to/CUP/mcp-monitor" }
  }
}
```

## How it works 🧭

```mermaid
flowchart LR
    A["AI agent"] <-->|"MCP over stdio"| M["mcp-monitor<br>Go, read-only"]
    B["Browser<br>127.0.0.1:5000"] <--> F["Flask dashboard<br>optional"]
    F <-->|"starts it and asks"| M
    M --> S["Operating system<br>CPU, memory, disks,<br>network, processes"]
```

## Web dashboard (optional, this machine only) 📊

From the root of the repo:

```bash
cd MCP/web
pip install -r requirements.txt
python app.py   # listens on 127.0.0.1:5000 by default, with debug off
```

Build the server first, as in the [quick start](#quick-start-). The dashboard looks for `mcp-monitor.exe` (Windows) or `mcp-monitor` (Linux, macOS), first in `MCP/bin/` and then in `CUP/`. If it is somewhere else, give the full path in the `MCP_MONITOR_PATH` environment variable:

```bash
MCP_MONITOR_PATH=/path/to/mcp-monitor python app.py                  # Linux, macOS
$env:MCP_MONITOR_PATH = "C:\path\to\mcp-monitor.exe"; python app.py   # Windows PowerShell
```

| Environment variable | What for |
| :-- | :-- |
| `HOST`, `PORT` | Change the address and port it listens on |
| `FLASK_DEBUG=1` | Turn debug on |
| `MCP_MONITOR_PATH` | Full path to the executable |

> [!CAUTION]
> **Don't** put the dashboard on the internet without authentication. It returns the process list and other information about the machine.

The page loads its styles and chart code from an external CDN, so the charts don't appear without internet access.

## Project layout 📁

| Location | Contents |
| :-- | :-- |
| `CUP/` | The MCP server in Go |
| `MCP/web/` | The Flask dashboard |
| `MCP/bin/` | `check_system.ps1` / `.bat`, examples of calling it on Windows. They don't need administrator rights. Copy `mcp-monitor.exe` in here, or point to it with `check_system.ps1 -Monitor <path>` |

The repo has no prebuilt binaries, to avoid supply chain risk.

## FAQ 🤔

### ❓ The dashboard shows an error and no data

Most likely it can't find the executable. Build it first, or set `MCP_MONITOR_PATH`. The details are in the terminal the dashboard server runs in.

### ❓ CPU usage is over 100

100 means one full core, so two full cores are 200.

### ❓ The old one-line JSON usage no longer works

Typing a line of JSON and getting `tools:` and `result:` back has been removed. Rebuild after updating.

## Development 🛠️

```bash
(cd CUP && go vet ./... && go test ./...)
(cd MCP/web && python -m unittest)    # the dashboard. Builds the Go program by itself
```

## Security notes 🔒

See [SECURITY.md](SECURITY.md) (mostly Chinese). Old versions came with a prebuilt exe, and the web example listened on 0.0.0.0 with debug on. Both have been removed or fixed. Please don't use the old binaries.

## License 📝

MIT, see [LICENSE](LICENSE). Maintenance: a personal project, looked after on a best-effort basis.
