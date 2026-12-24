# Smoke test of the trial package on Windows: first start, sign-in, second start, a hard kill, start again.
#   pwsh deploy/windows/trial/smoke.ps1 -Zip dist\smartldar-0.2.0-windows-amd64-trial.zip [-Folder DIR]
param([Parameter(Mandatory = $true)][string]$Zip, [string]$Folder = '')
$ErrorActionPreference = 'Stop'
# A path with a space and Chinese characters, as on many of the computers this is for.
if (-not $Folder) { $Folder = Join-Path ([IO.Path]::GetTempPath()) ('LDAR trial ' + [char]0x4F53 + [char]0x9A8C + ' ' + $PID) }
Add-Type -AssemblyName System.IO.Compression.FileSystem
[IO.Compression.ZipFile]::ExtractToDirectory((Resolve-Path $Zip).Path, $Folder)
$dir = (Get-ChildItem -LiteralPath $Folder -Directory)[0].FullName
if (-not (Get-ChildItem -LiteralPath $dir -Filter *.cmd)) { throw 'the file to double-click is missing' }
$state = Join-Path $dir 'trial-data\trial.json'

function Start-Trial([string]$log) {
    Start-Process -FilePath (Join-Path $dir 'smartldar.exe') -ArgumentList 'trial', '-no-browser' -PassThru -NoNewWindow -RedirectStandardOutput (Join-Path $Folder "$log.out") -RedirectStandardError (Join-Path $Folder "$log.err")
}
function Wait-Trial($p, [string]$log, [int]$seconds) {
    $end = (Get-Date).AddSeconds($seconds)
    while ((Get-Date) -lt $end) {
        if ($p.HasExited) { break }
        try {
            $st = Get-Content -Raw -LiteralPath $state | ConvertFrom-Json
            if ($st.ready -and (Invoke-RestMethod "http://127.0.0.1:$($st.port)/api/health" -TimeoutSec 2).ok) { return $st }
        } catch { }
        Start-Sleep -Milliseconds 500
    }
    Get-Content -LiteralPath (Join-Path $Folder "$log.out"), (Join-Path $Folder "$log.err") | ForEach-Object { Write-Host $_ }
    throw "the trial did not start ($log)"
}
function Get-Database { @(Get-CimInstance Win32_Process -Filter "Name = 'postgres.exe'" | Where-Object { $_.CommandLine -like '*trial-data*' -or $_.ExecutablePath -like "$Folder*" -or $_.ExecutablePath -like "$short*" -or $_.ExecutablePath -like '*\SmartLDAR-trial\*' }) }
$short = (New-Object -ComObject Scripting.FileSystemObject).GetFolder($Folder).ShortPath

$watch = [Diagnostics.Stopwatch]::StartNew()
$p = Start-Trial 'first'
$st = Wait-Trial $p 'first' 180
Write-Host "first start: $([int]$watch.Elapsed.TotalSeconds) s"
$head = @{ 'X-SmartLDAR' = '1' }
$body = @{ username = 'admin'; password = $st.password } | ConvertTo-Json
$null = Invoke-RestMethod "http://127.0.0.1:$($st.port)/api/auth/login" -Method Post -ContentType 'application/json' -Headers $head -Body $body -SessionVariable web
$before = (Invoke-RestMethod "http://127.0.0.1:$($st.port)/api/e/detection?size=1" -WebSession $web).total
if (-not $before) { throw 'no demo detections' }
Write-Host "signed in, $before detections"

$q = Start-Trial 'second'
if (-not $q.WaitForExit(30000)) { throw 'the second start should end by itself' }
if ($p.HasExited) { throw 'the second start ended the first' }
Write-Host 'second start: joined the first'

if (-not (Get-Database).Count) { throw 'the database process was not found' }
Stop-Process -Id $p.Id -Force
for ($i = 0; $i -lt 20 -and (Get-Database).Count; $i++) { Start-Sleep -Milliseconds 500 }
if ((Get-Database).Count) { throw 'the database outlived the program' }
Write-Host 'killed: the database ended too'

$watch.Restart()
$p = Start-Trial 'again'
$st = Wait-Trial $p 'again' 90
$null = Invoke-RestMethod "http://127.0.0.1:$($st.port)/api/auth/login" -Method Post -ContentType 'application/json' -Headers $head -Body $body -SessionVariable web
$after = (Invoke-RestMethod "http://127.0.0.1:$($st.port)/api/e/detection?size=1" -WebSession $web).total
if ($after -ne $before) { throw "records changed: $before, then $after" }
Write-Host "started again: $([int]$watch.Elapsed.TotalSeconds) s, records unchanged"
Stop-Process -Id $p.Id -Force
for ($i = 0; $i -lt 20 -and (Get-Database).Count; $i++) { Start-Sleep -Milliseconds 500 }
Start-Sleep 1
Remove-Item -LiteralPath $Folder -Recurse -Force
Write-Host 'trial package ok'
