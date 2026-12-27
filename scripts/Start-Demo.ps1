#Requires -Version 7.2
# Run in a dedicated pwsh process. No existing database or upstream key is used.
[CmdletBinding()]
param([ValidateRange(1024,65535)] [int] $Port = 8080,
      [ValidateRange(1024,65535)] [int] $DatabasePort = 55432,
      [switch] $Rebuild, [switch] $Check)
$ErrorActionPreference = 'Stop'
Set-Location (Split-Path -Parent $PSScriptRoot)
$local = Join-Path $PWD '.local'
$data = Join-Path $local 'postgres'
$pg = Split-Path (Get-Command psql.exe -ErrorAction Stop).Source
function Invoke-CheckedProgram([string] $Path, [string[]] $Arguments) {
    & $Path @Arguments
    if ($LASTEXITCODE -ne 0) { throw "$Path exited with $LASTEXITCODE" }
}
if ($DatabasePort -eq $Port) {
    throw 'Choose two distinct ports between 1024 and 65535.'
}
New-Item -Path $local -ItemType Directory -Force | Out-Null
if ($Rebuild -or !(Test-Path 'web/dist/index.html')) {
    Invoke-CheckedProgram 'npm.cmd' @('--prefix','web','ci')
    Invoke-CheckedProgram 'npm.cmd' @('--prefix','web','run','build')
}
$exe = Join-Path $local 'fan-api.exe'
Invoke-CheckedProgram 'go' @('build','-o',$exe,'.')
$pw = Join-Path $local 'db-password'
if (!(Test-Path (Join-Path $data 'PG_VERSION'))) {
    [guid]::NewGuid().ToString('N') | Set-Content -LiteralPath $pw -Encoding ascii
    Invoke-CheckedProgram (Join-Path $pg 'initdb.exe') @('-D',$data,'-U','fan_demo','--encoding=UTF8','--locale=C','-A','scram-sha-256',"--pwfile=$pw")
}
$pass = (Get-Content -LiteralPath $pw -Raw).Trim()
$env:DATABASE_URL = "postgres://fan_demo:${pass}@127.0.0.1:$DatabasePort/postgres?sslmode=disable"
$env:ADMIN_KEY = [guid]::NewGuid().ToString('N')
$env:LISTEN_ADDR = "127.0.0.1:$Port"
$env:CONFIG_FILE = Join-Path $local 'demo.yaml'
@'
models:
  - alias: demo
    model: local-echo
    input_usd: 1
    output_usd: 2
'@ | Set-Content -LiteralPath $env:CONFIG_FILE -Encoding utf8
$ctl = Join-Path $pg 'pg_ctl.exe'
Invoke-CheckedProgram $ctl @('-D',$data,'-l',(Join-Path $local 'postgres.log'),'-o',"-h 127.0.0.1 -p $DatabasePort",'-w','start')
try {
    if ($Check) {
        $app = Start-Process -FilePath $exe -WindowStyle Hidden -PassThru
        try {
            Start-Sleep -Seconds 2
            if ($app.HasExited) { throw 'Gateway did not start' }
            $headers = @{Authorization="Bearer $env:ADMIN_KEY"}
            $catalog = Invoke-RestMethod "http://$env:LISTEN_ADDR/admin/keys" -Headers $headers
            if ($catalog.models[0].alias -ne 'demo') { throw 'Demo missing' }
            Write-Host 'Demo check passed'
        } finally {
            if (!$app.HasExited) { Stop-Process -Id $app.Id }
        }
        return
    }
    Write-Host "http://$env:LISTEN_ADDR"
    Write-Host "Temporary ADMIN_KEY = $env:ADMIN_KEY"
    Write-Host 'Press Ctrl+C to stop. Local data stays in .local/'
    & $exe
} finally {
    & $ctl -D $data -m fast -w stop
}
