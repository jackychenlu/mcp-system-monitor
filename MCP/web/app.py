from flask import Flask, render_template, jsonify
import json
import subprocess
import os
import psutil
import time
from datetime import datetime
from threading import Thread

app = Flask(__name__)

MCP_PATH = os.path.join(
    os.path.dirname(os.path.dirname(__file__)), "bin", "mcp-monitor.exe"
)


def get_system_info():
    try:
        # CPU信息
        cpu_cmd = {"name": "get_cpu_info", "arguments": {"per_cpu": True}}
        cpu_result = subprocess.run(
            [MCP_PATH],
            input=json.dumps(cpu_cmd).encode(),
            capture_output=True,
            text=True,
        )
        cpu_data = json.loads(cpu_result.stdout.split("result: ")[1])["data"]

        # 内存信息
        mem_cmd = {"name": "get_memory_info", "arguments": {}}
        mem_result = subprocess.run(
            [MCP_PATH],
            input=json.dumps(mem_cmd).encode(),
            capture_output=True,
            text=True,
        )
        mem_data = json.loads(mem_result.stdout.split("result: ")[1])["data"]

        # 进程信息
        proc_cmd = {
            "name": "get_process_info",
            "arguments": {"limit": 10, "sort_by": "memory"},
        }
        proc_result = subprocess.run(
            [MCP_PATH],
            input=json.dumps(proc_cmd).encode(),
            capture_output=True,
            text=True,
        )
        proc_data = json.loads(proc_result.stdout.split("result: ")[1])["data"]

        return {
            "cpu": cpu_data,
            "memory": mem_data,
            "processes": proc_data,
            "timestamp": datetime.now().strftime("%Y-%m-%d %H:%M:%S"),
        }
    except Exception as e:
        return {"error": str(e)}


@app.route("/")
def index():
    return render_template("index.html")


@app.route("/api/system_info")
def system_info():
    return jsonify(get_system_info())


if __name__ == "__main__":
    app.run(host="0.0.0.0", port=5000, debug=True)
