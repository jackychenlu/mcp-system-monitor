"""儀表板測試：會編譯真正的 Go 執行檔再呼叫，不用假資料。

執行方式：cd MCP/web && python -m unittest
"""
import asyncio
import os
import shutil
import subprocess
import sys
import tempfile
import unittest
from unittest import mock

from mcp import Client, StdioServerParameters

import app as dashboard

CUP = os.path.join(dashboard.REPO_ROOT, "CUP")


class DashboardTest(unittest.TestCase):
    def setUp(self):
        self.client = dashboard.app.test_client()

    def get(self, monitor):
        with mock.patch.dict(os.environ, {"MCP_MONITOR_PATH": monitor}):
            return self.client.get("/api/system_info")


@unittest.skipUnless(shutil.which("go"), "需要 Go 才能編譯 mcp-monitor")
class RealMonitorTest(DashboardTest):
    @classmethod
    def setUpClass(cls):
        folder = tempfile.TemporaryDirectory()
        cls.addClassCleanup(folder.cleanup)
        cls.monitor = os.path.join(folder.name, dashboard.MONITOR_NAME)
        subprocess.run(["go", "build", "-o", cls.monitor, "."], cwd=CUP, check=True)

    def test_returns_data(self):
        response = self.get(self.monitor)
        self.assertEqual(response.status_code, 200, response.get_json())
        data = response.get_json()
        self.assertGreater(data["cpu"]["count"], 0)
        self.assertGreater(data["memory"]["virtual_memory"]["total"], 0)
        processes = data["processes"]["processes"]
        self.assertTrue(0 < len(processes) <= 10)
        memory = [p["memory_percent"] for p in processes]
        self.assertEqual(memory, sorted(memory, reverse=True))

    def test_sort_by_cpu(self):
        with mock.patch.dict(os.environ, {"MCP_MONITOR_PATH": self.monitor}):
            data = self.client.get("/api/system_info?sort=cpu").get_json()
        cpu = [p["cpu_percent"] for p in data["processes"]["processes"]]
        self.assertEqual(cpu, sorted(cpu, reverse=True))

    def test_cpu_percent_sees_load(self):
        busy = subprocess.Popen(
            [sys.executable, "-c", "print(flush=True)\nwhile True: pass"],
            stdout=subprocess.PIPE,
        )
        try:
            busy.stdout.readline()  # 等子程序真的開始跑，才開始取樣
            readings = [
                self.get(self.monitor).get_json()["cpu"]["percent"] for _ in range(3)
            ]
        finally:
            busy.kill()
            busy.communicate()
        self.assertTrue(all(0 < percent <= 100 for percent in readings), readings)

    def test_official_client_lists_and_calls_all_tools(self):
        async def run():
            async with Client(StdioServerParameters(command=self.monitor)) as client:
                names = sorted(tool.name for tool in (await client.list_tools()).tools)
                return {name: await client.call_tool(name, {}) for name in names}

        results = asyncio.run(run())
        self.assertEqual(
            list(results),
            [
                "get_cpu_info",
                "get_disk_info",
                "get_host_info",
                "get_listening_ports",
                "get_memory_info",
                "get_network_info",
                "get_process_info",
            ],
        )
        for name, result in results.items():
            self.assertFalse(result.is_error, name)
            self.assertTrue(result.structured_content, name)

    def test_tool_error_is_raised(self):
        async def run():
            async with Client(StdioServerParameters(command=self.monitor)) as client:
                with self.assertRaisesRegex(RuntimeError, "get_disk_info: .+"):
                    await dashboard.call_tool(
                        client, "get_disk_info", {"path": "no/such"}
                    )

        asyncio.run(run())


class FailureTest(DashboardTest):
    def test_missing_override(self):
        with self.assertLogs(dashboard.app.logger, "ERROR"):
            response = self.get(os.path.join(tempfile.gettempdir(), "no-such-monitor"))
        self.assertEqual(response.status_code, 503)
        self.assertIn("MCP_MONITOR_PATH", response.get_json()["error"])

    def test_unexpected_failure_is_logged_not_exposed(self):
        # Python 直譯器不是 MCP 伺服器，連線會失敗
        with (
            mock.patch.object(dashboard, "TIMEOUT_SECONDS", 1),
            self.assertLogs(dashboard.app.logger, "ERROR") as logs,
        ):
            response = self.get(sys.executable)
        self.assertEqual(response.status_code, 500)
        self.assertEqual(
            response.get_json(), {"error": "failed to collect system info"}
        )
        self.assertIn("Traceback", "\n".join(logs.output))


class FindMonitorTest(unittest.TestCase):
    def setUp(self):
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.root = folder.name
        for patcher in (
            mock.patch.object(dashboard, "REPO_ROOT", self.root),
            mock.patch.dict(os.environ),
        ):
            patcher.start()
            self.addCleanup(patcher.stop)
        os.environ.pop("MCP_MONITOR_PATH", None)

    def touch(self, *parts):
        path = os.path.join(self.root, *parts)
        os.makedirs(os.path.dirname(path), exist_ok=True)
        open(path, "w").close()
        return path

    def test_finds_binary_where_readme_builds_it(self):
        path = self.touch("CUP", dashboard.MONITOR_NAME)
        self.assertEqual(dashboard.find_monitor(), path)

    def test_prefers_mcp_bin(self):
        self.touch("CUP", dashboard.MONITOR_NAME)
        path = self.touch("MCP", "bin", dashboard.MONITOR_NAME)
        self.assertEqual(dashboard.find_monitor(), path)

    def test_override_wins(self):
        self.touch("CUP", dashboard.MONITOR_NAME)
        path = self.touch("elsewhere")
        os.environ["MCP_MONITOR_PATH"] = path
        self.assertEqual(dashboard.find_monitor(), path)

    def test_not_found_says_what_to_do(self):
        with self.assertRaisesRegex(dashboard.MonitorNotFound, "go build"):
            dashboard.find_monitor()


if __name__ == "__main__":
    unittest.main()
