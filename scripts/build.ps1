$ErrorActionPreference = 'Stop'

$Root = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)
$FrontendDir = Join-Path $Root 'src/frontend'
$BackendDir = Join-Path $Root 'src/backend'
$EmbedDist = Join-Path $BackendDir 'web/dist'
$OutDir = Join-Path $Root 'tmp/build'

Write-Host '[1/4] Building frontend (vue-tsc + vite)...'
if (-not (Test-Path (Join-Path $FrontendDir 'node_modules'))) {
  pnpm --dir $FrontendDir install --frozen-lockfile
  if ($LASTEXITCODE -ne 0) { throw 'pnpm install failed' }
}
pnpm --dir $FrontendDir build
if ($LASTEXITCODE -ne 0) { throw 'frontend build failed' }

Write-Host "[2/4] Syncing frontend dist -> $EmbedDist..."
if (Test-Path $EmbedDist) { Remove-Item -Recurse -Force $EmbedDist }
New-Item -ItemType Directory -Force -Path $EmbedDist | Out-Null
Copy-Item -Recurse -Force (Join-Path $FrontendDir 'dist/*') $EmbedDist

Write-Host '[3/4] Compiling Windows single binary...'
New-Item -ItemType Directory -Force -Path $OutDir | Out-Null
Push-Location $BackendDir
try {
  $env:CGO_ENABLED = '0'
  go build -trimpath -ldflags='-s -w -X dingdong-pipeline-range/backend/internal/buildinfo.Mode=prod' -o (Join-Path $OutDir 'dingdong-pipeline-range.exe') .
  if ($LASTEXITCODE -ne 0) { throw 'go build failed' }
} finally {
  Pop-Location
}

Write-Host '[4/4] Build artifact:'
Get-Item (Join-Path $OutDir 'dingdong-pipeline-range.exe') | Format-List FullName, Length
Write-Host "BUILD_OK: $(Join-Path $OutDir 'dingdong-pipeline-range.exe')"
