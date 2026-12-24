from flask import Flask, jsonify, render_template, request
from mcp import Client, StdioServerParameters
import asyncio
import os
from datetime import datetime

app = Flask(__name__)

REPO_ROOT = os.path.dirname(
    os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
)
MONITOR_NAME = "mcp-monitor.exe" if os.name == "nt" else "mcp-monitor"
TIMEOUT_SECONDS = 15


class MonitorNotFound(Exception):
    """找不到 mcp-monitor 執行檔。"""


def find_monitor():
    """回傳執行檔路徑：先看 MCP_MONITOR_PATH，再找 MCP/bin/ 與 CUP/。"""
    override = os.environ.get("MCP_MONITOR_PATH")
    if override:
        if os.path.isfile(override):
            return override
        raise MonitorNotFound("MCP_MONITOR_PATH 指定的檔案不存在，請檢查路徑")

    for folder in (("MCP", "bin"), ("CUP",)):
        path = os.path.join(REPO_ROOT, *folder, MONITOR_NAME)
        if os.path.isfile(path):
            return path
    raise MonitorNotFound(
        f"找不到 {MONITOR_NAME}，請先在 CUP/ 編譯（go build -o {MONITOR_NAME} .），"
        "或用環境變數 MCP_MONITOR_PATH 指定路徑"
    )


async def call_tool(client, name, arguments):
    result = await client.call_tool(name, arguments)
    if result.is_error:
        raise RuntimeError(f"{name}: {result.content[0].text}")
    return result.structured_content


async def collect(monitor, sort_by="memory"):
    """啟動 MCP 伺服器，用同一個連線呼叫儀表板需要的工具。"""
    async with asyncio.timeout(TIMEOUT_SECONDS):
        async with Client(StdioServerParameters(command=monitor)) as client:
            return {
                "cpu": await call_tool(client, "get_cpu_info", {"per_cpu": False}),
                "memory": await call_tool(client, "get_memory_info", {}),
                "processes": await call_tool(
                    client, "get_process_info", {"limit": 10, "sort_by": sort_by}
                ),
                "timestamp": datetime.now().strftime("%Y-%m-%d %H:%M:%S"),
            }


def get_system_info(sort_by="memory"):
    return asyncio.run(collect(find_monitor(), sort_by))


@app.route("/")
def index():
    return render_template("index.html")


@app.route("/api/system_info")
def system_info():
    sort_by = "cpu" if request.args.get("sort") == "cpu" else "memory"
    try:
        return jsonify(get_system_info(sort_by))
    except MonitorNotFound as e:
        app.logger.error("%s", e)
        return jsonify({"error": str(e)}), 503
    except Exception:
        app.logger.exception("failed to collect system info")
        return jsonify({"error": "failed to collect system info"}), 500


if __name__ == "__main__":
    host = os.environ.get("HOST", "127.0.0.1")
    port = int(os.environ.get("PORT", "5000"))
    debug = os.environ.get("FLASK_DEBUG") == "1"
    app.run(host=host, port=port, debug=debug)
