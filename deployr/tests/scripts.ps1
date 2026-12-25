$ErrorActionPreference='Stop'
if($env:GITHUB_ACTIONS -ne 'true'){throw 'CI only'}
$dir=New-Item -ItemType Directory -Path "$env:RUNNER_TEMP\Script tests"
Copy-Item client.ps1,export.ps1,finish.ps1 $dir
Set-Location $dir
try {
    & .\client.ps1
    throw 'Client ran outside PE'
} catch {if($_.Exception.Message -ne 'WinPE only'){throw}}
Write-Host 'PASS client refuses normal Windows'
@{Extensions=$true;Dark=$true;Left=$true;Updates=$false;Apps=@()} | ConvertTo-Json | Set-Content profile.json -Encoding UTF8
& .\finish.ps1
if((Get-ItemProperty 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced').HideFileExt -ne 0){throw 'Finish did not set preferences'}
Write-Host 'PASS finish without WinGet or Windows Update'
& .\export.ps1 | Out-Null
Write-Host 'PASS local driver export'
