$ErrorActionPreference = 'Stop'
$root = (Get-Item -LiteralPath (Join-Path $PSScriptRoot '../..')).FullName
$sdk = Join-Path $root '.go-local\go'
if (Test-Path -LiteralPath (Join-Path $sdk 'bin\go.exe')) {
    $go = Join-Path $sdk 'bin\go.exe'
    $env:GOROOT = $sdk
    $work = Join-Path $root '.go-local'
    $env:GOCACHE = Join-Path $work 'build-cache'
    $env:GOTMPDIR = Join-Path $work 'tmp'
    $env:GOPATH = Join-Path $work 'gopath'
    $env:TEST_TELEMETRY_DIR = Join-Path $work 'telemetry'
    [IO.Directory]::CreateDirectory($env:GOTMPDIR) | Out-Null
} else {
    $go = (Get-Command go -ErrorAction Stop).Source
    $sdk = (& $go env GOROOT).Trim()
}
$dir = Join-Path $root '.local'
[IO.Directory]::CreateDirectory($dir) | Out-Null
Push-Location -LiteralPath $dir
try {
    if ((Test-Path cert.pem) -or (Test-Path key.pem)) { throw 'Файлы сертификата уже существуют.' }
    & $go run (Join-Path $sdk 'src\crypto\tls\generate_cert.go') -host 'localhost,127.0.0.1' -ecdsa-curve P256 -ca
    if ($LASTEXITCODE -ne 0) { throw 'Не удалось создать сертификат.' }
} finally { Pop-Location }
