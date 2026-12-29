# Read-only. No files are restored or started. Nothing is sent to Microsoft.
[CmdletBinding()]
param()
$ErrorActionPreference = 'Stop'
function Select-SundDetection {
    param($Detections, $Threats)
    $names = @{}
    foreach ($t in $Threats) { $names[[string]$t.ThreatID] = $t.ThreatName }
    foreach ($item in $Detections) {
        $targets = foreach ($resource in $item.Resources) {
            if ($resource -match '^webfile:') { continue }
            if ($resource -match '(?i)[\\/]Sund-(\d+(?:\.\d+)+)-Windows-x64(?: \(\d+\))?\.zip(?:->.*)?$') {
                "Sund $($Matches[1]) ZIP"
            } elseif ($resource -match '(?i)[\\/]Sund\.exe$') {
                if ($resource -match '(?i)[\\/]Sund-(\d+(?:\.\d+)+)-Windows-x64(?: \(\d+\))?[\\/]Sund\.exe$') {
                    "Sund $($Matches[1]) EXE"
                } else { 'Sund.exe (version unknown)' }
            }
        }
        if (!$targets) { continue }
        [pscustomobject]@{
            DetectionTime = $item.InitialDetectionTime
            LastChange = $item.LastThreatStatusChangeTime
            Target = ($targets | Sort-Object -Unique) -join ', '
            ThreatName = $names[[string]$item.ThreatID]
            ThreatID = $item.ThreatID
            ActionSuccess = $item.ActionSuccess
            StatusID = $item.ThreatStatusID
        }
    }
}
if ($MyInvocation.InvocationName -ne '.') {
    $status = Get-MpComputerStatus
    Write-Output "Current definitions: $($status.AntivirusSignatureVersion)"
    $rows = @(Select-SundDetection -Detections (Get-MpThreatDetection) -Threats (Get-MpThreat))
    if (!$rows) { Write-Output 'No matching detection in local history. This is not a security verdict.' }
    $rows | Sort-Object DetectionTime -Descending | Format-List
}
