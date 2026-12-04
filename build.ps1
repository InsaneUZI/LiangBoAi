#!/usr/bin/env pwsh
# sub2api build script (Windows PowerShell)
# Usage: powershell -ExecutionPolicy Bypass -File .\build.ps1

$ErrorActionPreference = "Stop"

# 项目根目录（脚本所在目录）
$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Definition
Set-Location $ScriptDir

Write-Host "==> [1/2] 构建前端" -ForegroundColor Cyan
Set-Location -Path "$ScriptDir\frontend"
pnpm install
if ($LASTEXITCODE -ne 0) { throw "pnpm install 失败" }
pnpm run build
if ($LASTEXITCODE -ne 0) { throw "pnpm run build 失败" }

Write-Host "==> [2/2] 构建后端（嵌入前端，linux/amd64）" -ForegroundColor Cyan
Set-Location -Path "$ScriptDir\backend"

$env:CGO_ENABLED = "0"
$env:GOOS        = "linux"
$env:GOARCH      = "amd64"

go build -tags embed -ldflags="-X" -o sub2api ./cmd/server
if ($LASTEXITCODE -ne 0) { throw "go build 失败" }

Write-Host "==> 构建完成：$ScriptDir\backend\sub2api" -ForegroundColor Green
