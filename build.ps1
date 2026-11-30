# Build on Windows (PowerShell). Needs Go 1.26.6+.
param([string]$Version = "1.3.0")
New-Item -ItemType Directory -Force dist | Out-Null
$env:GOOS = "windows"; $env:GOARCH = "amd64"
go build -trimpath -ldflags "-s -w -H=windowsgui -X main.version=$Version" -o dist/lumio-beatpet.exe .
Copy-Item LICENSE, NOTICE.md, README.md dist/
Compress-Archive -Force -Path dist/lumio-beatpet.exe, dist/LICENSE, dist/NOTICE.md, dist/README.md -DestinationPath "dist/LumioBeatPet-$Version-windows-amd64.zip"
Write-Host "built dist/LumioBeatPet-$Version-windows-amd64.zip"
