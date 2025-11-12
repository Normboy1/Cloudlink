# run inside agent\ folder
$env:GOOS="windows"; $env:GOARCH="amd64"
go build -o cloudnode-agent-win.exe ./main.go
# create a .bat wrapper
@"
@echo off
setlocal
"%~dp0cloudnode-agent-win.exe"
"@> run_agent_win.bat
Write-Host "Built cloudnode-agent-win.exe and run_agent_win.bat"
