# 透過 MCP 呼叫每個工具並顯示結果。
# 不需要系統管理員權限，也不會自我提權；部分程序資訊可能因權限不足而缺漏。
param([string]$Monitor = (Join-Path $PSScriptRoot "mcp-monitor.exe"))

$ErrorActionPreference = "Stop"
# Windows PowerShell 5.1 用 [Console]::InputEncoding 寫入子程序的 stdin；
# 帶 BOM 的 UTF-8 會讓第一則 MCP 訊息變成無效的 JSON，所以指定不帶 BOM。
$utf8 = New-Object System.Text.UTF8Encoding $false
$oldInputEncoding = [Console]::InputEncoding
$oldOutputEncoding = [Console]::OutputEncoding
[Console]::InputEncoding = $utf8
[Console]::OutputEncoding = $utf8

$startInfo = New-Object System.Diagnostics.ProcessStartInfo
$startInfo.FileName = $Monitor
$startInfo.UseShellExecute = $false
$startInfo.RedirectStandardInput = $true
$startInfo.RedirectStandardOutput = $true
$startInfo.StandardOutputEncoding = $utf8
$server = [System.Diagnostics.Process]::Start($startInfo)

function Send-Message([hashtable]$Message) {
    $Message.jsonrpc = "2.0"
    $server.StandardInput.WriteLine(($Message | ConvertTo-Json -Compress -Depth 10))
    $server.StandardInput.Flush()
}

# 送出請求並等待同一個 id 的回應
$script:lastId = 0
function Invoke-Request([string]$Method, [hashtable]$Params) {
    $script:lastId++
    Send-Message @{ id = $script:lastId; method = $Method; params = $Params }
    while ($null -ne ($line = $server.StandardOutput.ReadLine())) {
        $response = $line | ConvertFrom-Json
        if ($response.id -eq $script:lastId) {
            if ($response.error) { throw "${Method}: $($response.error.message)" }
            return $response.result
        }
    }
    throw "${Method}: 伺服器沒有回應就結束了"
}

function Show-Tool([string]$Title, [string]$Name, [hashtable]$Arguments = @{}) {
    Write-Host "`n$Title" -ForegroundColor Green
    $result = Invoke-Request "tools/call" @{ name = $Name; arguments = $Arguments }
    if ($result.isError) {
        Write-Host $result.content[0].text -ForegroundColor Red
    } else {
        Write-Output $result.content[0].text
    }
}

try {
    $null = Invoke-Request "initialize" @{
        protocolVersion = "2025-06-18"
        capabilities    = @{}
        clientInfo      = @{ name = "check_system"; version = "1.0.0" }
    }
    Send-Message @{ method = "notifications/initialized" }

    Show-Tool "CPU" "get_cpu_info" @{ per_cpu = $true }
    Show-Tool "記憶體" "get_memory_info"
    Show-Tool "磁碟" "get_disk_info" @{ all_partitions = $true }
    Show-Tool "網路" "get_network_info"
    Show-Tool "主機" "get_host_info"
    Show-Tool "程序" "get_process_info" @{ limit = 5; sort_by = "cpu" }
} finally {
    $server.StandardInput.Close()
    if (-not $server.WaitForExit(5000)) { $server.Kill() }
    [Console]::InputEncoding = $oldInputEncoding
    [Console]::OutputEncoding = $oldOutputEncoding
}
