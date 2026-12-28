#Requires -RunAsAdministrator
$ErrorActionPreference = 'Stop'
$root = Join-Path $env:ProgramFiles 'Sund'
$data = Join-Path $env:ProgramData 'SundService'
$binary = Join-Path $root 'Sund.exe'
$owner = [Security.Principal.WindowsIdentity]::GetCurrent().User.Value
if (Get-Service -Name Sund -ErrorAction SilentlyContinue) { throw 'Sund finns redan. Avinstallera tjansten innan du installerar om den.' }
if (Get-NetTCPConnection -State Listen -LocalPort 9284 -ErrorAction SilentlyContinue) { throw 'Port 9284 anvands. Stang Sund innan du fortsatter.' }
foreach ($path in @($root,$data)) {
    if (Test-Path -LiteralPath $path) {
        $item = Get-Item -LiteralPath $path -Force
        if (($item.Attributes -band [IO.FileAttributes]::ReparsePoint) -or -not $item.PSIsContainer) { throw "Ogiltig mapp $path" }
        $sid = (Get-Acl -LiteralPath $path).GetOwner([Security.Principal.SecurityIdentifier]).Value
        if ($sid -notin @($owner,'S-1-5-32-544','S-1-5-18')) { throw "Kontrollera agare for $path" }
    } else { New-Item -ItemType Directory -Path $path | Out-Null }
}
& icacls.exe $data /inheritance:r /grant:r '*S-1-5-18:(OI)(CI)F' '*S-1-5-32-544:(OI)(CI)F' '*S-1-5-19:(OI)(CI)M' "*${owner}:(OI)(CI)RX" | Out-Null
if ($LASTEXITCODE -ne 0) { throw 'Kunde inte skydda datamappen.' }
Copy-Item -LiteralPath (Join-Path $PSScriptRoot "engine") -Destination $root -Recurse -Force
Copy-Item -LiteralPath (Join-Path $PSScriptRoot 'Sund.exe') -Destination $binary -Force
$command = '"' + $binary + '" --service'
$result = Invoke-CimMethod -ClassName Win32_Service -MethodName Create -Arguments @{
    Name = 'Sund'
    DisplayName = 'Sund - Transmission'
    PathName = $command
    ServiceType = [byte]16
    ErrorControl = [byte]1
    StartMode = 'Automatic'
    DesktopInteract = $false
    StartName = 'NT AUTHORITY\LocalService'
}
if ($result.ReturnValue -ne 0) { throw "Tjansten kunde inte skapas. Kod $($result.ReturnValue)" }
Start-Service -Name Sund
Write-Output 'Sund startad. Kor Sund.exe som din vanliga anvandare for att oppna klienten.'
