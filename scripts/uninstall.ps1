$ErrorActionPreference = "Stop"
$BinaryPath = Join-Path $HOME ".local\bin\crack.exe"

if (Test-Path $BinaryPath) {
    Remove-Item -Force $BinaryPath
    Write-Host "removed crack.exe from $BinaryPath"
} else {
    Write-Host "crack.exe was not found at $BinaryPath"
}
