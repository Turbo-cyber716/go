param(
    [string]$ApiBase = "http://localhost:8080",
    [int]$DeviceId = 0
)

$ErrorActionPreference = "Stop"
$ApiBase = $ApiBase.TrimEnd("/")

$email = Read-Host "账号邮箱"
$securePassword = Read-Host "账号密码" -AsSecureString
$passwordPtr = [Runtime.InteropServices.Marshal]::SecureStringToBSTR($securePassword)
try {
    $password = [Runtime.InteropServices.Marshal]::PtrToStringBSTR($passwordPtr)
} finally {
    [Runtime.InteropServices.Marshal]::ZeroFreeBSTR($passwordPtr)
}

try {
    $login = Invoke-RestMethod -Method Post -Uri "$ApiBase/api/v1/auth/login" -ContentType "application/json" -Body (@{
        email = $email
        password = $password
    } | ConvertTo-Json)
} finally {
    $password = $null
    $securePassword.Dispose()
}

$headers = @{ Authorization = "Bearer $($login.access_token)" }
$deviceList = Invoke-RestMethod -Method Get -Uri "$ApiBase/api/v1/devices" -Headers $headers
if ($DeviceId -eq 0) {
    Write-Host "已绑定设备："
    $deviceList.items | Format-Table id, device_name, status
    $DeviceId = [int](Read-Host "输入要测试的设备 ID")
}
$device = $deviceList.items | Where-Object { $_.id -eq $DeviceId } | Select-Object -First 1
if (-not $device) { throw "当前账号没有绑定设备 ID $DeviceId" }
if ($device.status -ne "online") { throw "设备当前不在线。请先启动电视 App 或 Windows 模拟器。" }

$session = Invoke-RestMethod -Method Post -Uri "$ApiBase/api/v1/devices/$DeviceId/sessions" -Headers $headers -ContentType "application/json" -Body "{}"
Write-Host "控制请求已发送，Session ID：$($session.session_id)"
Write-Host "真实电视请在电视上选择“允许本次控制”；模拟器需使用 -auto-approve-sessions。"

try {
    $deadline = (Get-Date).AddMinutes(2)
    $status = "requested"
    while ((Get-Date) -lt $deadline) {
        Start-Sleep -Seconds 2
        $state = Invoke-RestMethod -Method Get -Uri "$ApiBase/api/v1/devices/$DeviceId/session" -Headers $headers
        $status = $state.session.status
        Write-Host "会话状态：$status"
        if ($status -eq "active") { break }
        if ($status -in @("rejected", "expired", "ended")) { throw "控制请求未获批准：$status" }
    }
    if ($status -ne "active") { throw "等待电视授权超时。" }

    $result = Invoke-RestMethod -Method Post -Uri "$ApiBase/api/v1/devices/$DeviceId/commands" -Headers $headers -ContentType "application/json" -Body (@{ command = "enter" } | ConvertTo-Json)
    Write-Host "遥控命令响应："
    $result | Format-List
    if ($result.status -eq "simulated") {
        Write-Host "模拟器已接收命令。此结果不代表真实电视执行。" -ForegroundColor Green
    }
} finally {
    try {
        Invoke-RestMethod -Method Post -Uri "$ApiBase/api/v1/sessions/$($session.session_id)/end" -Headers $headers -ContentType "application/json" -Body "{}" | Out-Null
        Write-Host "控制会话已结束。"
    } catch {
        Write-Warning "结束会话请求未成功；会话仍会在电视断线或最长 30 分钟后失效。"
    }
}
