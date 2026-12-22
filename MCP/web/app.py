from flask import Flask, render_template, jsonify
import json
import subprocess
import os
from datetime import datetime

app = Flask(__name__)

REPO_ROOT = os.path.dirname(
    os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
)
MONITOR_NAME = "mcp-monitor.exe" if os.name == "nt" else "mcp-monitor"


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


def call_tool(monitor, name, arguments):
    completed = subprocess.run(
        [monitor],
        input=json.dumps({"name": name, "arguments": arguments}),
        capture_output=True,
        text=True,
        encoding="utf-8",  # Go 端固定輸出 UTF-8，不能用 Windows 的預設編碼
        errors="replace",
        timeout=15,
    )
    for line in completed.stdout.splitlines():
        if line.startswith("result: "):
            response = json.loads(line[len("result: "):])
            if response["status"] != "success":
                raise RuntimeError(f"{name}: {response.get('error')}")
            return response["data"]
    raise RuntimeError(
        f"{name}: 沒有收到結果 (exit {completed.returncode}) {completed.stderr.strip()}"
    )


def get_system_info():
    monitor = find_monitor()
    return {
        "cpu": call_tool(monitor, "get_cpu_info", {"per_cpu": False}),
        "memory": call_tool(monitor, "get_memory_info", {}),
        "processes": call_tool(
            monitor, "get_process_info", {"limit": 10, "sort_by": "memory"}
        ),
        "timestamp": datetime.now().strftime("%Y-%m-%d %H:%M:%S"),
    }


@app.route("/")
def index():
    return render_template("index.html")


@app.route("/api/system_info")
def system_info():
    try:
        return jsonify(get_system_info())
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
