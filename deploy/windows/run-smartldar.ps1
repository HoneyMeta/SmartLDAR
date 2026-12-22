# Runs smartldar.exe with the settings in smartldar.env (KEY=VALUE per line, # starts a comment).
#
#   powershell -ExecutionPolicy Bypass -File run-smartldar.ps1                 # serve
#   powershell -ExecutionPolicy Bypass -File run-smartldar.ps1 db status       # any other subcommand
#   powershell -ExecutionPolicy Bypass -File run-smartldar.ps1 admin reset-password -user admin
#
# Start at boot with a scheduled task (run once in an elevated PowerShell, adjust the folder):
#   $a = New-ScheduledTaskAction -Execute powershell.exe -Argument '-NoProfile -ExecutionPolicy Bypass -File C:\SmartLDAR\run-smartldar.ps1'
#   $t = New-ScheduledTaskTrigger -AtStartup
#   $s = New-ScheduledTaskSettingsSet -RestartCount 3 -RestartInterval (New-TimeSpan -Minutes 1) -ExecutionTimeLimit 0
#   Register-ScheduledTask -TaskName SmartLDAR -Action $a -Trigger $t -Settings $s -User SYSTEM -RunLevel Highest
[CmdletBinding(PositionalBinding = $false)]
param(
    [string]$EnvFile = '',
    [Parameter(ValueFromRemainingArguments = $true)][string[]]$Command
)
$ErrorActionPreference = 'Stop'
# Windows PowerShell 5.1 leaves $PSScriptRoot empty in parameter defaults, so the default is set here.
if (-not $EnvFile) { $EnvFile = Join-Path $PSScriptRoot 'smartldar.env' }
if (-not (Test-Path $EnvFile)) { throw "settings file not found: $EnvFile (copy smartldar.env.example)" }
foreach ($line in Get-Content -Encoding UTF8 $EnvFile) {
    $t = $line.Trim()
    if ($t -eq '' -or $t.StartsWith('#')) { continue }
    $kv = $t -split '=', 2
    if ($kv.Count -ne 2) { throw "bad line in ${EnvFile}: $t" }
    [Environment]::SetEnvironmentVariable($kv[0].Trim(), $kv[1].Trim(), 'Process')
}
if (-not $Command -or $Command.Count -eq 0) { $Command = @('serve') }
& (Join-Path $PSScriptRoot 'smartldar.exe') @Command
exit $LASTEXITCODE
