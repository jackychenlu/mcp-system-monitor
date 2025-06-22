# 检查是否以管理员权限运行
$isAdmin = ([Security.Principal.WindowsPrincipal] [Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
if (-not $isAdmin) {
    Write-Host "请以管理员权限运行此脚本！" -ForegroundColor Red
    Start-Process powershell -Verb RunAs -ArgumentList "-File `"$PSCommandPath`""
    exit
}

# 定义函数来发送命令并获取结果
function Send-Command {
    param (
        [string]$command
    )
    Write-Host "`n执行: $command" -ForegroundColor Cyan
    $command | .\mcp-monitor.exe
}

# 检查CPU信息
Write-Host "`n检查CPU信息..." -ForegroundColor Green
$cpuCmd = @{
    name = "get_cpu_info"
    arguments = @{
        per_cpu = $true
    }
} | ConvertTo-Json
Send-Command $cpuCmd

# 检查内存信息
Write-Host "`n检查内存信息..." -ForegroundColor Green
$memCmd = @{
    name = "get_memory_info"
    arguments = @{}
} | ConvertTo-Json
Send-Command $memCmd

# 检查磁盘信息
Write-Host "`n检查磁盘信息..." -ForegroundColor Green
$diskCmd = @{
    name = "get_disk_info"
    arguments = @{
        all_partitions = $true
    }
} | ConvertTo-Json
Send-Command $diskCmd

# 检查网络信息
Write-Host "`n检查网络信息..." -ForegroundColor Green
$netCmd = @{
    name = "get_network_info"
    arguments = @{}
} | ConvertTo-Json
Send-Command $netCmd

# 检查主机信息
Write-Host "`n检查主机信息..." -ForegroundColor Green
$hostCmd = @{
    name = "get_host_info"
    arguments = @{}
} | ConvertTo-Json
Send-Command $hostCmd

# 检查进程信息
Write-Host "`n检查进程信息..." -ForegroundColor Green
$procCmd = @{
    name = "get_process_info"
    arguments = @{
        limit = 5
        sort_by = "cpu"
    }
} | ConvertTo-Json
Send-Command $procCmd

Write-Host "`n按任意键继续..." -ForegroundColor Yellow
$null = $Host.UI.RawUI.ReadKey("NoEcho,IncludeKeyDown") 