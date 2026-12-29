$ErrorActionPreference = 'Stop'
. "$PSScriptRoot/Defender-report.ps1"
$demo = @(
    @{ ThreatID=11; Resources=@('containerfile:_C:\Users\person\Sund-0.12-Windows-x64 (1).zip','webfile:_https://example.invalid/secret') },
    @{ ThreatID=12; Resources=@('file:_C:\Users\person\Sund-0.9-Windows-x64\Sund.exe') },
    @{ ThreatID=13; Resources=@('file:_C:\Users\person\Other.exe') }
)
$rows = @(Select-SundDetection $demo @(@{ThreatID=11;ThreatName='Sample'}))
if ($rows.Count -ne 2 -or $rows[0].ThreatName -ne 'Sample' -or $rows[0].Target -ne 'Sund 0.12 ZIP' -or $rows[1].Target -ne 'Sund 0.9 EXE') { throw 'Incorrect mapping' }
if (($rows | ConvertTo-Json) -match 'secret|person|https:') { throw 'Sensitive data in report' }
try {
    & "$PSScriptRoot/Verify-Publisher.ps1" -File "$PSScriptRoot/Defender-report.ps1" -PublisherCertSHA256 ('0' * 64)
    throw 'Unexpectedly accepted unsigned file'
} catch {
    if ($_.Exception.Message -ne 'Missing or invalid embedded Authenticode signature.') { throw }
}
Write-Output 'Report filters and unsigned-file rejection passed'
