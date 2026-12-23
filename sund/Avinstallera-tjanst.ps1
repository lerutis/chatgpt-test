#Requires -RunAsAdministrator
$ErrorActionPreference = 'Stop'
$service = Get-CimInstance -ClassName Win32_Service -Filter "Name='Sund'"
if (-not $service -or $service.PathName -notlike '*\Sund\Sund.exe*--service*') { throw 'Sund-tjansten hittades inte.' }
if ($service.State -ne 'Stopped') { Stop-Service -Name Sund }
& sc.exe delete Sund
if ($LASTEXITCODE -ne 0) { throw 'Kunde inte avinstallera tjansten.' }
Write-Output 'Tjansten ar borttagen. Programfiler, data och hamtade filer finns kvar.'
