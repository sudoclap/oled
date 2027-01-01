# Run from the source folder while a single OLED Comet instance is active.
param([ValidateRange(5, 3600)][int]$Seconds = 60)
$ErrorActionPreference = 'Stop'
$apps = @(Get-Process -Name OLED-Comet)
if ($apps.Count -ne 1) { throw 'Wait until exactly one OLED Comet process is running.' }
$app = $apps[0]
$cpu = $app.TotalProcessorTime.TotalSeconds
$memory = $app.PrivateMemorySize64
$handles = $app.HandleCount
$clock = [Diagnostics.Stopwatch]::StartNew()
Start-Sleep -Seconds $Seconds
$app.Refresh()
if ($app.HasExited) { throw 'OLED Comet stopped during the sample.' }
$used = $app.TotalProcessorTime.TotalSeconds - $cpu
$capacity = $clock.Elapsed.TotalSeconds * [Environment]::ProcessorCount
[pscustomobject]@{
    ProcessId = $app.Id
    CpuPercentOfMachine = [Math]::Round(100 * $used / $capacity, 4)
    PrivateMiBStart = [Math]::Round($memory / 1MB, 2)
    PrivateMiBEnd = [Math]::Round($app.PrivateMemorySize64 / 1MB, 2)
    HandlesStart = $handles
    HandlesEnd = $app.HandleCount
}
