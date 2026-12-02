param([string]$Image = 'devops-lab7-employee:local')
$ErrorActionPreference = 'Stop'
$containerName = 'lab7-check-' + [guid]::NewGuid().ToString('N').Substring(0, 10)
$dockerBin = 'C:\Program Files\Docker\Docker\resources\bin'
if (Test-Path $dockerBin) { $env:PATH = $dockerBin + ';' + $env:PATH }
Push-Location (Split-Path $PSScriptRoot -Parent)
try {
    New-Item -ItemType Directory -Path artifacts -Force | Out-Null
    & docker run -d --name $containerName -p '127.0.0.1::8080' -p '127.0.0.1::9090' $Image
    if ($LASTEXITCODE -ne 0) { throw 'Container did not start' }
    $httpPort = (& docker inspect -f '{{(index (index .NetworkSettings.Ports "8080/tcp") 0).HostPort}}' $containerName).Trim()
    $grpcPort = (& docker inspect -f '{{(index (index .NetworkSettings.Ports "9090/tcp") 0).HostPort}}' $containerName).Trim()
    $base = 'http://127.0.0.1:' + $httpPort
    Write-Output "Image: $Image; HTTP: $base; gRPC: 127.0.0.1:$grpcPort"
    & docker image inspect -f 'Image={{.Id}} User={{.Config.User}} Size={{.Size}}' $Image
    $created = $null
    for ($attempt = 0; $attempt -lt 20; $attempt++) {
        $raw = & curl.exe -fsS --connect-timeout 2 -X POST "$base/employees" -H 'Content-Type: application/json' --data-binary '@samples/create-employee.json' 2>$null
        if ($LASTEXITCODE -eq 0) { $created = $raw | ConvertFrom-Json; break }
        Start-Sleep -Milliseconds 300
    }
    if (-not $created.id) { throw 'Create failed' }
    Write-Output "POST /employees: $raw"
    $found = & curl.exe -fsS "$base/employees/$($created.id)"
    if ($LASTEXITCODE -ne 0) { throw 'GetByID failed' }
    Write-Output "GET /employees/id: $found"
    & curl.exe -fsS -X PATCH "$base/employees/$($created.id)/position" -H 'Content-Type: application/json' --data-binary '@samples/change-position.json'
    if ($LASTEXITCODE -ne 0) { throw 'ChangePosition failed' }
    $afterRaw = & curl.exe -fsS "$base/employees/$($created.id)"
    $after = $afterRaw | ConvertFrom-Json
    $expected = Get-Content 'samples/change-position.json' -Raw | ConvertFrom-Json
    if ($after.employee.position -ne $expected.position) { throw 'Position not persisted' }
    Write-Output "GET after PATCH: $afterRaw"
    $grpcurl = Join-Path $env:USERPROFILE 'go\bin\grpcurl.exe'
    if (Test-Path $grpcurl) {
        & $grpcurl -plaintext "127.0.0.1:$grpcPort" list
        if ($LASTEXITCODE -ne 0) { throw 'gRPC reflection failed' }
        $requestPath = Join-Path (Get-Location) 'artifacts/grpc-request.json'
        [IO.File]::WriteAllText($requestPath, ('{"id":"' + $created.id + '"}'))
        $grpcRaw = Get-Content $requestPath -Raw | & $grpcurl -plaintext -d '@' "127.0.0.1:$grpcPort" employee.v1.EmployeeService/GetByID
        if ($LASTEXITCODE -ne 0) { throw 'gRPC GetByID failed' }
        Write-Output "gRPC GetByID: $grpcRaw"
        $grpcEmployee = $grpcRaw | ConvertFrom-Json
        if ($grpcEmployee.employee.position -ne $expected.position) { throw 'HTTP/gRPC shared storage check failed' }
    }
    Write-Output 'PASS: container HTTP operations, persistence and available gRPC checks'
} finally {
    & docker rm -f $containerName 2>$null | Out-Null
    Pop-Location
}
