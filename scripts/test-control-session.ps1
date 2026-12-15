param(
    [string]$ApiBase = "http://localhost:8080",
    [int]$DeviceId = 0
)

$ErrorActionPreference = "Stop"
$ApiBase = $ApiBase.TrimEnd("/")

$email = Read-Host "Account email"
$securePassword = Read-Host "Account password" -AsSecureString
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
    Write-Host "Bound devices:"
    $deviceList.items | Format-Table id, device_name, status
    $DeviceId = [int](Read-Host "Enter the device ID to test")
}
$device = $deviceList.items | Where-Object { $_.id -eq $DeviceId } | Select-Object -First 1
if (-not $device) { throw "This account has no device with ID $DeviceId" }
if ($device.status -ne "online") { throw "Device is offline. Start the TV app or Windows simulator first." }

$session = Invoke-RestMethod -Method Post -Uri "$ApiBase/api/v1/devices/$DeviceId/sessions" -Headers $headers -ContentType "application/json" -Body "{}"
Write-Host "Control request sent. Session ID: $($session.session_id)"
Write-Host "On a real TV, approve the request on screen. For the CLI simulator, use -auto-approve-sessions."

try {
    $deadline = (Get-Date).AddMinutes(2)
    $status = "requested"
    while ((Get-Date) -lt $deadline) {
        Start-Sleep -Seconds 2
        $state = Invoke-RestMethod -Method Get -Uri "$ApiBase/api/v1/devices/$DeviceId/session" -Headers $headers
        $status = $state.session.status
        Write-Host "Session status: $status"
        if ($status -eq "active") { break }
        if ($status -in @("rejected", "expired", "ended")) { throw "Control request was not approved: $status" }
    }
    if ($status -ne "active") { throw "Timed out waiting for TV approval." }

    $result = Invoke-RestMethod -Method Post -Uri "$ApiBase/api/v1/devices/$DeviceId/commands" -Headers $headers -ContentType "application/json" -Body (@{ command = "enter" } | ConvertTo-Json)
    Write-Host "Remote command response:"
    $result | Format-List
    if ($result.status -eq "simulated") {
        Write-Host "The simulator received the command. This does not mean a real TV executed it." -ForegroundColor Green
    }
} finally {
    try {
        Invoke-RestMethod -Method Post -Uri "$ApiBase/api/v1/sessions/$($session.session_id)/end" -Headers $headers -ContentType "application/json" -Body "{}" | Out-Null
        Write-Host "Control session ended."
    } catch {
        Write-Warning "Could not end the session. It will expire when the TV disconnects or after 30 minutes."
    }
}
