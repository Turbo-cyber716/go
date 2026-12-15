param(
    [string]$ApiBase = "http://localhost:8080",
    [string]$DeviceName = "Windows 浏览器虚拟电视"
)

$ErrorActionPreference = "Stop"
$ApiBase = $ApiBase.TrimEnd("/")
$secureKey = Read-Host "请输入服务端 ADMIN_API_KEY（输入内容不会明文显示）" -AsSecureString
$pointer = [Runtime.InteropServices.Marshal]::SecureStringToBSTR($secureKey)

try {
    $adminKey = [Runtime.InteropServices.Marshal]::PtrToStringBSTR($pointer)
    if ([string]::IsNullOrWhiteSpace($adminKey) -or $adminKey.Length -lt 32) {
        throw "ADMIN_API_KEY 不能为空且至少需要 32 个字符。"
    }

    $adminHeaders = @{ Authorization = "Bearer $adminKey" }
    Write-Host ""
    Write-Host "[1/3] 正在申请一次性设备注册码..." -ForegroundColor Cyan
    $enrollment = Invoke-RestMethod -Method Post -Uri "$ApiBase/api/v1/admin/device-enrollment-codes" -Headers $adminHeaders -ContentType "application/json" -Body "{}"

    $deviceUUID = [guid]::NewGuid().ToString("N")
    $registrationBody = @{
        device_uuid = $deviceUUID
        device_name = $DeviceName
        manufacturer = "Windows"
        model = "Browser Simulator"
        android_version = "Windows"
        app_version = "1.0.0-simulator"
    } | ConvertTo-Json -Compress

    Write-Host "[2/3] 正在注册虚拟电视..." -ForegroundColor Cyan
    $device = Invoke-RestMethod -Method Post -Uri "$ApiBase/api/v1/tv/register" -Headers @{ "X-Device-Enrollment-Code" = $enrollment.enrollment_code } -ContentType "application/json" -Body $registrationBody

    Write-Host "[3/3] 正在生成网页绑定配对码..." -ForegroundColor Cyan
    $pairing = Invoke-RestMethod -Method Post -Uri "$ApiBase/api/v1/tv/pairing-code" -Headers @{ Authorization = "Bearer $($device.device_token)" } -ContentType "application/json" -Body "{}"

    Write-Host ""
    Write-Host "虚拟电视创建成功。" -ForegroundColor Green
    Write-Host "设备编号：$($device.device_id)"
    Write-Host "设备名称：$DeviceName"
    Write-Host "配对码（5 分钟有效）：$($pairing.pairing_code)" -ForegroundColor Yellow
    Write-Host ""
    Write-Host "请登录网页端，在设备管理页面输入上面的 6 位配对码。"
    Write-Host "然后打开 /simulator，将下面的设备 Token 粘贴到虚拟电视页面："
    Write-Host $device.device_token -ForegroundColor Yellow
    Write-Host ""
    Write-Host "安全提示：设备 Token 只显示这一次。请勿截图公开、提交 Git 或发送给他人。"
}
catch {
    Write-Host ""
    Write-Host "创建虚拟电视失败：$($_.Exception.Message)" -ForegroundColor Red
    if ($_.ErrorDetails.Message) {
        Write-Host "服务端返回：$($_.ErrorDetails.Message)" -ForegroundColor DarkRed
    }
    exit 1
}
finally {
    if ($pointer -ne [IntPtr]::Zero) {
        [Runtime.InteropServices.Marshal]::ZeroFreeBSTR($pointer)
    }
    $adminKey = $null
    $secureKey = $null
}
