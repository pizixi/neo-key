param(
    [string]$OutputDir = "release",
    [string]$TargetOS = $(if ($IsWindows) { "windows" } elseif ($IsMacOS) { "darwin" } else { "linux" }),
    [string]$TargetArch = "amd64",
    [switch]$SkipInstall
)

$ErrorActionPreference = "Stop"

function Require-Command {
    param([string]$Name)

    if (-not (Get-Command $Name -ErrorAction SilentlyContinue)) {
        throw "未找到命令：$Name"
    }
}

function Write-Step {
    param([string]$Message)
    Write-Host "==> $Message" -ForegroundColor Cyan
}

function Remove-FrontendBuildCaches {
    param(
        [string[]]$Paths,
        [string[]]$KeepFiles = @()
    )

    foreach ($path in $Paths) {
        if (-not (Test-Path -LiteralPath $path)) {
            continue
        }

        Write-Step "清理前端缓存目录：$path"
        Remove-Item -LiteralPath $path -Recurse -Force
    }

    foreach ($file in $KeepFiles) {
        $parent = Split-Path -Parent $file
        if (-not (Test-Path -LiteralPath $parent)) {
            New-Item -ItemType Directory -Force -Path $parent | Out-Null
        }
        if (-not (Test-Path -LiteralPath $file)) {
            New-Item -ItemType File -Path $file | Out-Null
        }
    }
}

$repoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
$webRoot = Join-Path $repoRoot "apps/web"
$configPath = Join-Path $repoRoot "config/app.yaml"

if (-not (Test-Path $configPath)) {
    throw "缺少配置文件：$configPath"
}

Require-Command go
Require-Command pnpm
Require-Command node

$releaseRoot = Join-Path $repoRoot $OutputDir
$packageRoot = Join-Path $releaseRoot "neo-key-$TargetOS-$TargetArch"
$apiOutDir = Join-Path $packageRoot "api"
$configOutDir = Join-Path $packageRoot "config"
$uploadsDir = Join-Path $packageRoot "uploads"
$apiBinaryName = if ($TargetOS -eq "windows") { "neo-key-api.exe" } else { "neo-key-api" }
$apiBinaryPath = Join-Path $apiOutDir $apiBinaryName
$frontendCachePaths = @(
    (Join-Path $repoRoot "apps/web/.next"),
    (Join-Path $repoRoot "apps/web/out"),
    (Join-Path $repoRoot "apps/api-go/internal/http/frontend/dist"),
    (Join-Path $repoRoot "apps/web/node_modules")
)
$frontendCacheKeepFiles = @(
    (Join-Path $repoRoot "apps/api-go/internal/http/frontend/dist/.gitkeep")
)
$packageSucceeded = $false

Write-Step "准备输出目录：$packageRoot"
if (Test-Path $packageRoot) {
    Remove-Item -LiteralPath $packageRoot -Recurse -Force
}
New-Item -ItemType Directory -Force -Path $apiOutDir, $configOutDir, $uploadsDir | Out-Null

Push-Location $repoRoot
try {
    if (-not $SkipInstall) {
        Write-Step "安装前端依赖"
        Push-Location $webRoot
        try {
            & pnpm install --frozen-lockfile
            if ($LASTEXITCODE -ne 0) {
                throw "pnpm install 执行失败"
            }
        } finally {
            Pop-Location
        }
    }

    Write-Step "构建前端静态资源并同步到 Go embed 目录"
    Push-Location $webRoot
    try {
        & pnpm run build:embed
        if ($LASTEXITCODE -ne 0) {
            throw "pnpm build:embed 执行失败"
        }
    } finally {
        Pop-Location
    }

    Write-Step "构建 Go 后端二进制 ($TargetOS/$TargetArch)"
    $env:CGO_ENABLED = "0"
    $env:GOOS = $TargetOS
    $env:GOARCH = $TargetArch
    Push-Location (Join-Path $repoRoot "apps/api-go")
    try {
        & go build -trimpath -ldflags="-s -w" -o $apiBinaryPath ./cmd/server
        if ($LASTEXITCODE -ne 0) {
            throw "go build 执行失败"
        }
    } finally {
        Pop-Location
        Remove-Item Env:CGO_ENABLED -ErrorAction SilentlyContinue
        Remove-Item Env:GOOS -ErrorAction SilentlyContinue
        Remove-Item Env:GOARCH -ErrorAction SilentlyContinue
    }

    Write-Step "复制 YAML 配置文件"
    Copy-Item $configPath (Join-Path $configOutDir "app.yaml") -Force

    $startPs1 = @"
`$ErrorActionPreference = "Stop"
`$env:ORION_KEY_CONFIG = Join-Path `$PSScriptRoot "config/app.yaml"
`$apiBinary = Join-Path `$PSScriptRoot "api/$apiBinaryName"

Write-Host "启动 Neo Key: `$apiBinary" -ForegroundColor Cyan
& `$apiBinary
"@
    Set-Content -Path (Join-Path $packageRoot "start.ps1") -Value $startPs1 -Encoding UTF8

    $startSh = @'
#!/usr/bin/env sh
set -eu

ROOT="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
CONFIG_FILE="${ORION_KEY_CONFIG:-$ROOT/config/app.yaml}"
API_BIN="$ROOT/api/__API_BINARY_NAME__"

echo "启动 Neo Key: $API_BIN"
ORION_KEY_CONFIG="$CONFIG_FILE" exec "$API_BIN"
'@
    $startSh = $startSh -replace "__API_BINARY_NAME__", $apiBinaryName
    Set-Content -Path (Join-Path $packageRoot "start.sh") -Value $startSh -Encoding UTF8

    $readme = @"
Neo Key 打包输出
===================

目录说明：
- api/        Go 后端二进制（已内嵌前端静态资源）
- config/     YAML 配置文件
- uploads/    上传目录（预留）

启动方式：
- Windows: powershell -ExecutionPolicy Bypass -File .\start.ps1
- Linux/macOS: chmod +x ./start.sh && ./start.sh

    说明：
- 当前前端静态资源已通过 Go embed 打进后端二进制
- 启动单个 API 二进制即可同时提供页面和 /api 接口
"@
    Set-Content -Path (Join-Path $packageRoot "README.txt") -Value $readme -Encoding UTF8
    $packageSucceeded = $true
} finally {
    Pop-Location
    if ($packageSucceeded) {
        Remove-FrontendBuildCaches -Paths $frontendCachePaths -KeepFiles $frontendCacheKeepFiles
    }
}

Write-Step "打包完成：$packageRoot"
