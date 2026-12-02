param([switch]$Security)
$ErrorActionPreference = 'Stop'
Push-Location (Split-Path $PSScriptRoot -Parent)
try {
    New-Item -ItemType Directory -Path artifacts -Force | Out-Null
    if ($env:OS -eq 'Windows_NT' -and (Test-Path 'C:\msys64\ucrt64\bin\gcc.exe')) {
        $env:PATH = 'C:\msys64\ucrt64\bin;' + $env:PATH
        $env:CGO_ENABLED = '1'
    }
    function Invoke-Check([string]$Program, [string[]]$Arguments, [string]$Log) {
        Write-Output ("RUN: " + $Program + ' ' + ($Arguments -join ' '))
        & $Program @Arguments 2>&1 | Tee-Object -FilePath $Log
        if ($LASTEXITCODE -ne 0) { throw "Check failed: $Program" }
    }
    Invoke-Check go @('version') 'artifacts/go-version.txt'
    $unformatted = & gofmt -l .
    if ($LASTEXITCODE -ne 0 -or $unformatted) { throw "Run gofmt: $unformatted" }
    Invoke-Check go @('mod', 'verify') 'artifacts/modules.txt'
    Invoke-Check go @('build', './...') 'artifacts/build.txt'
    Invoke-Check go @('vet', './...') 'artifacts/vet.txt'
    Invoke-Check go @('test', '-v', '-race', '-coverpkg=./...', '-coverprofile=artifacts/coverage.out', '-covermode=atomic', './...') 'artifacts/tests.txt'
    Invoke-Check go @('tool', 'cover', '-func=artifacts/coverage.out') 'artifacts/coverage-summary.txt'
    Invoke-Check go @('tool', 'cover', '-html=artifacts/coverage.out', '-o=artifacts/coverage.html') 'artifacts/coverage-html.txt'
    $toolDirectory = Join-Path (Split-Path (Split-Path (Get-Location) -Parent) -Parent) 'tools\lab7'
    $lint = Join-Path $toolDirectory 'golangci-lint.exe'
    if (Test-Path $lint) { Invoke-Check $lint @('run', './...') 'artifacts/lint.txt' }
    if ($Security) {
        Invoke-Check (Join-Path $toolDirectory 'govulncheck.exe') @('./...') 'artifacts/govulncheck.txt'
        Invoke-Check (Join-Path $toolDirectory 'gosec.exe') @('-exclude-generated', '-fmt=json', '-out=artifacts/gosec.json', './...') 'artifacts/gosec-log.txt'
    }
    Write-Output 'PASS: all requested local checks completed'
} finally { Pop-Location }
