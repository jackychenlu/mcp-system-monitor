# MCP System Monitor

一个通过 Model Context Protocol (MCP)暴露系统指标的系统监控工具。该工具允许 LLM 通过 MCP 兼容接口获取实时系统信息。

## 功能

该工具提供以下监控能力：

- **CPU 信息**：使用率百分比、核心数量和详细的 CPU 信息
- **内存信息**：虚拟内存和交换内存使用情况
- **磁盘信息**：磁盘使用情况、分区和 I/O 统计
- **网络信息**：网络接口、连接和流量统计
- **主机信息**：系统详情、运行时间、启动时间和用户
- **进程信息**：进程列表、排序和详细的每个进程统计

## 安装

```bash
git clone https://github.com/jackychenlu/mcp-system-monitor.git
cd mcp-system-monitor/CUP
go build
```

需要 Go 1.25 或更高版本。

## 使用方法

运行编译后的二进制文件：

```bash
./mcp-monitor
```

服务器将在 stdio 模式下启动，准备与 MCP 兼容的 LLM 客户端通信。客户端设置见根目录的 [README](../README.md)。

## 贡献

欢迎贡献！请随时提交 Pull Request。

## 许可证

Apache-2.0 license
