# Comprueba el port completo (Go + frontend). Ejecutar desde la raíz del repo:
#   powershell -ExecutionPolicy Bypass -File scripts\verify.ps1
$ErrorActionPreference = 'Continue'

$failed = @()

function Run-Step([string] $name, [scriptblock] $action) {
    Write-Host "`n=== $name ===" -ForegroundColor Cyan
    & $action
    if ($LASTEXITCODE -ne 0) {
        $script:failed += $name
    }
}

Run-Step 'go mod tidy' { go mod tidy }
Run-Step 'go build ./...' { go build ./... }
Run-Step 'go vet ./...' { go vet ./... }
Run-Step 'go test ./...' { go test ./... -count=1 }

Push-Location frontend
try {
    Run-Step 'npm install' { npm install }
    Run-Step 'npm run check' { npm run check }
}
finally {
    Pop-Location
}

Write-Host "`nRecuerda aplicar las migraciones a tu base de datos si no lo has hecho:" -ForegroundColor Yellow
Write-Host '  Get-ChildItem migrations\*.sql | Sort-Object Name | ForEach-Object { psql $env:DATABASE_URL -f $_.FullName }'

if ($failed.Count -gt 0) {
    Write-Host "`nFallaron: $($failed -join ', ')" -ForegroundColor Red
    exit 1
}
Write-Host "`nTodo en verde." -ForegroundColor Green
