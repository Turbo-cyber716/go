param(
    [string]$ApiBase = "http://localhost:8080",
    [string]$DeviceName = "Windows Browser TV Simulator"
)

$ErrorActionPreference = "Stop"
$ApiBase = $ApiBase.TrimEnd("/")
$secureKey = Read-Host "Enter ADMIN_API_KEY (input is hidden)" -AsSecureString
$pointer = [Runtime.InteropServices.Marshal]::SecureStringToBSTR($secureKey)

try {
    $adminKey = [Runtime.InteropServices.Marshal]::PtrToStringBSTR($pointer)
    if ([string]::IsNullOrWhiteSpace($adminKey) -or $adminKey.Length -lt 32) {
        throw "ADMIN_API_KEY is required and must contain at least 32 characters."
    }

    $adminHeaders = @{ Authorization = "Bearer $adminKey" }
    Write-Host ""
    Write-Host "[1/3] Requesting a one-time device enrollment code..." -ForegroundColor Cyan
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

    Write-Host "[2/3] Registering the virtual TV..." -ForegroundColor Cyan
    $device = Invoke-RestMethod -Method Post -Uri "$ApiBase/api/v1/tv/register" -Headers @{ "X-Device-Enrollment-Code" = $enrollment.enrollment_code } -ContentType "application/json" -Body $registrationBody

    Write-Host "[3/3] Generating a pairing code..." -ForegroundColor Cyan
    $pairing = Invoke-RestMethod -Method Post -Uri "$ApiBase/api/v1/tv/pairing-code" -Headers @{ Authorization = "Bearer $($device.device_token)" } -ContentType "application/json" -Body "{}"

    Write-Host ""
    Write-Host "Virtual TV created successfully." -ForegroundColor Green
    Write-Host "Device ID: $($device.device_id)"
    Write-Host "Device name: $DeviceName"
    Write-Host "Pairing code (valid for 5 minutes): $($pairing.pairing_code)" -ForegroundColor Yellow
    Write-Host ""
    Write-Host "Sign in to the web app and enter the 6-digit pairing code on the Devices page."
    Write-Host "Next open /simulator and paste the device token below:"
    Write-Host $device.device_token -ForegroundColor Yellow
    Write-Host ""
    Write-Host "Security: the device token is shown only once. Do not publish, commit, or share it."
}
catch {
    Write-Host ""
    Write-Host "Virtual TV creation failed: $($_.Exception.Message)" -ForegroundColor Red
    if ($_.ErrorDetails.Message) {
        Write-Host "Server response: $($_.ErrorDetails.Message)" -ForegroundColor DarkRed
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
