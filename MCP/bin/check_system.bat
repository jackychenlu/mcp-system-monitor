@echo off
echo Checking CPU Information...
powershell -Command "$cpu = @{name='get_cpu_info';arguments=@{per_cpu=$true}} | ConvertTo-Json; $cpu | .\mcp-monitor.exe"

echo.
echo Checking Memory Information...
powershell -Command "$mem = @{name='get_memory_info';arguments=@{}} | ConvertTo-Json; $mem | .\mcp-monitor.exe"

echo.
echo Checking Disk Information...
powershell -Command "$disk = @{name='get_disk_info';arguments=@{all_partitions=$true}} | ConvertTo-Json; $disk | .\mcp-monitor.exe"

echo.
echo Checking Network Information...
powershell -Command "$net = @{name='get_network_info';arguments=@{}} | ConvertTo-Json; $net | .\mcp-monitor.exe"

echo.
echo Checking Host Information...
powershell -Command "$host = @{name='get_host_info';arguments=@{}} | ConvertTo-Json; $host | .\mcp-monitor.exe"

echo.
echo Checking Process Information...
powershell -Command "$proc = @{name='get_process_info';arguments=@{limit=5;sort_by='cpu'}} | ConvertTo-Json; $proc | .\mcp-monitor.exe"

pause 