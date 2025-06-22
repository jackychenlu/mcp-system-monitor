@echo off
echo 正在启动MCP Web监控系统...
cd /d %~dp0
python -m pip install -r requirements.txt
python app.py
pause 